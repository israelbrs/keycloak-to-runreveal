package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"run-reveal-logging-worker/internal/database"
	"run-reveal-logging-worker/internal/models"

	"github.com/sirupsen/logrus"
)

// Pipeline representa um pipeline de processamento de eventos
type Pipeline struct {
	// Configurações
	config *PipelineConfig
	logger *logrus.Logger
	
	// Componentes
	db    *database.DB
	pools *ObjectPools
	
	// Channels para comunicação entre stages
	fetchChan     chan *FetchItem
	processChan   chan *ProcessItem
	serializeChan chan *SerializeItem
	writeChan     chan *WriteItem
	
	// Worker pools
	fetchPool     *WorkerPool
	processPool   *WorkerPool
	serializePool *WorkerPool
	writePool     *WorkerPool
	
	// Controle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	
	// Métricas
	metrics *PipelineMetrics
}

// PipelineConfig contém configurações do pipeline
type PipelineConfig struct {
	BufferSize       int
	FetchWorkers     int
	ProcessWorkers   int
	SerializeWorkers int
	WriteWorkers     int
	
	// Configurações de processamento
	StartTime int64
	EndTime   int64
	BatchSize int
	OutputFile string
	
	// Função de conversão
	ConvertFunc func(*models.KeycloakEvent, *models.RunRevealEvent) error
}

// Items para cada stage do pipeline
type FetchItem struct {
	BatchID int
	Offset  int
	Limit   int
}

type ProcessItem struct {
	BatchID int
	Events  []*models.KeycloakEvent
}

type SerializeItem struct {
	BatchID        int
	ConvertedEvents []*models.RunRevealEvent
}

type WriteItem struct {
	BatchID   int
	JSONLines [][]byte
}

// PipelineMetrics contém métricas do pipeline
type PipelineMetrics struct {
	mu sync.RWMutex
	
	TotalBatches     int64 `json:"total_batches"`
	ProcessedBatches int64 `json:"processed_batches"`
	TotalEvents      int64 `json:"total_events"`
	ProcessedEvents  int64 `json:"processed_events"`
	ErrorCount       int64 `json:"error_count"`
	
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	
	// Throughput por stage
	FetchThroughput     float64 `json:"fetch_throughput"`
	ProcessThroughput   float64 `json:"process_throughput"`
	SerializeThroughput float64 `json:"serialize_throughput"`
	WriteThroughput     float64 `json:"write_throughput"`
}

// NewPipeline cria um novo pipeline
func NewPipeline(config *PipelineConfig, db *database.DB, pools *ObjectPools, logger *logrus.Logger) *Pipeline {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Pipeline{
		config: config,
		logger: logger,
		db:     db,
		pools:  pools,
		ctx:    ctx,
		cancel: cancel,
		
		// Inicializa channels com buffer
		fetchChan:     make(chan *FetchItem, config.BufferSize),
		processChan:   make(chan *ProcessItem, config.BufferSize),
		serializeChan: make(chan *SerializeItem, config.BufferSize),
		writeChan:     make(chan *WriteItem, config.BufferSize),
		
		metrics: &PipelineMetrics{
			StartTime: time.Now(),
		},
	}
}

// Start inicia o pipeline
func (p *Pipeline) Start() error {
	p.logger.Info("Iniciando pipeline de processamento")
	
	// Cria worker pools para cada stage
	p.fetchPool = NewWorkerPool(p.config.FetchWorkers, p.config.BufferSize, p.logger)
	p.processPool = NewWorkerPool(p.config.ProcessWorkers, p.config.BufferSize, p.logger)
	p.serializePool = NewWorkerPool(p.config.SerializeWorkers, p.config.BufferSize, p.logger)
	p.writePool = NewWorkerPool(p.config.WriteWorkers, p.config.BufferSize, p.logger)
	
	// Inicia worker pools
	p.fetchPool.Start()
	p.processPool.Start()
	p.serializePool.Start()
	p.writePool.Start()
	
	// Inicia stages do pipeline
	p.wg.Add(4)
	go p.fetchStage()
	go p.processStage()
	go p.serializeStage()
	go p.writeStage()
	
	// Calcula número total de batches
	totalEvents, err := p.db.CountEventsByDateRange(p.config.StartTime, p.config.EndTime)
	if err != nil {
		return fmt.Errorf("erro ao contar eventos: %w", err)
	}
	
	p.metrics.mu.Lock()
	p.metrics.TotalEvents = int64(totalEvents)
	p.metrics.TotalBatches = int64((totalEvents + p.config.BatchSize - 1) / p.config.BatchSize)
	p.metrics.mu.Unlock()
	
	// Envia jobs de fetch
	go p.generateFetchJobs(totalEvents)
	
	return nil
}

// Stop para o pipeline
func (p *Pipeline) Stop() {
	p.logger.Info("Parando pipeline...")
	
	p.cancel()
	
	// Para worker pools
	if p.fetchPool != nil {
		p.fetchPool.Stop()
	}
	if p.processPool != nil {
		p.processPool.Stop()
	}
	if p.serializePool != nil {
		p.serializePool.Stop()
	}
	if p.writePool != nil {
		p.writePool.Stop()
	}
	
	// Espera stages terminarem
	p.wg.Wait()
	
	p.metrics.mu.Lock()
	p.metrics.EndTime = time.Now()
	p.metrics.mu.Unlock()
	
	p.logger.Info("Pipeline parado")
}

// Wait espera o pipeline terminar
func (p *Pipeline) Wait() {
	p.logger.Info("Aguardando conclusão do pipeline...")

	// Cria um canal para sinalizar quando o WaitGroup terminar
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	// Aguarda com timeout e logs periódicos
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			p.logger.Info("Pipeline concluído com sucesso")
			return
		case <-ticker.C:
			metrics := p.GetMetrics()
			p.logger.WithFields(logrus.Fields{
				"processed_batches": metrics.ProcessedBatches,
				"total_batches":     metrics.TotalBatches,
				"processed_events":  metrics.ProcessedEvents,
				"total_events":      metrics.TotalEvents,
			}).Info("Pipeline em andamento...")
		}
	}
}

// generateFetchJobs gera jobs de fetch
func (p *Pipeline) generateFetchJobs(totalEvents int) {
	defer close(p.fetchChan)
	defer p.logger.Debug("Geração de fetch jobs concluída")

	totalBatches := (totalEvents + p.config.BatchSize - 1) / p.config.BatchSize
	p.logger.WithFields(logrus.Fields{
		"total_events": totalEvents,
		"batch_size":   p.config.BatchSize,
		"total_batches": totalBatches,
	}).Info("Iniciando geração de fetch jobs")

	batchID := 0
	for offset := 0; offset < totalEvents; offset += p.config.BatchSize {
		select {
		case p.fetchChan <- &FetchItem{
			BatchID: batchID,
			Offset:  offset,
			Limit:   p.config.BatchSize,
		}:
			batchID++
			if batchID%10 == 0 {
				p.logger.Debugf("Gerados %d/%d fetch jobs", batchID, totalBatches)
			}
		case <-p.ctx.Done():
			p.logger.Debug("Contexto cancelado durante geração de fetch jobs")
			return
		}
	}

	p.logger.Infof("Todos os %d fetch jobs foram gerados", batchID)
}

// fetchStage executa o stage de fetch
func (p *Pipeline) fetchStage() {
	defer p.wg.Done()
	defer close(p.processChan)
	defer p.logger.Debug("FetchStage finalizado")

	p.logger.Debug("FetchStage iniciado")

	for {
		select {
		case item, ok := <-p.fetchChan:
			if !ok {
				p.logger.Debug("Canal de fetch fechado - finalizando fetchStage")
				return
			}
			
			// Busca eventos do banco
			p.logger.Debugf("Buscando batch %d: offset=%d, limit=%d", item.BatchID, item.Offset, item.Limit)

			events, err := p.db.GetEventsByDateRange(
				p.config.StartTime,
				p.config.EndTime,
				item.Limit,
				item.Offset,
			)

			if err != nil {
				p.logger.Errorf("Erro ao buscar eventos (batch %d): %v", item.BatchID, err)
				p.incrementErrorCount()
				continue
			}

			p.logger.Debugf("Batch %d buscado: %d eventos encontrados", item.BatchID, len(events))
			
			// Envia para próximo stage
			select {
			case p.processChan <- &ProcessItem{
				BatchID: item.BatchID,
				Events:  events,
			}:
			case <-p.ctx.Done():
				return
			}
			
		case <-p.ctx.Done():
			return
		}
	}
}

// processStage executa o stage de processamento
func (p *Pipeline) processStage() {
	defer p.wg.Done()
	defer close(p.serializeChan)
	defer p.logger.Debug("ProcessStage finalizado")

	p.logger.Debug("ProcessStage iniciado")

	for {
		select {
		case item, ok := <-p.processChan:
			if !ok {
				p.logger.Debug("Canal de process fechado - finalizando processStage")
				return
			}
			
			convertedEvents := make([]*models.RunRevealEvent, 0, len(item.Events))
			
			// Converte eventos
			for _, event := range item.Events {
				runRevealEvent := p.pools.GetRunRevealEvent()
				
				err := p.config.ConvertFunc(event, runRevealEvent)
				if err != nil {
					p.logger.Errorf("Erro ao converter evento %s: %v", event.ID, err)
					p.pools.PutRunRevealEvent(runRevealEvent)
					p.incrementErrorCount()
					continue
				}
				
				convertedEvents = append(convertedEvents, runRevealEvent)
			}
			
			// Envia para próximo stage
			select {
			case p.serializeChan <- &SerializeItem{
				BatchID:         item.BatchID,
				ConvertedEvents: convertedEvents,
			}:
			case <-p.ctx.Done():
				// Retorna eventos para o pool
				for _, event := range convertedEvents {
					p.pools.PutRunRevealEvent(event)
				}
				return
			}
			
		case <-p.ctx.Done():
			return
		}
	}
}

// serializeStage executa o stage de serialização
func (p *Pipeline) serializeStage() {
	defer p.wg.Done()
	defer close(p.writeChan)
	defer p.logger.Debug("SerializeStage finalizado")

	p.logger.Debug("SerializeStage iniciado")

	for {
		select {
		case item, ok := <-p.serializeChan:
			if !ok {
				p.logger.Debug("Canal de serialize fechado - finalizando serializeStage")
				return
			}
			
			jsonLines := make([][]byte, 0, len(item.ConvertedEvents))
			
			// Serializa eventos
			for _, event := range item.ConvertedEvents {
				jsonData, err := json.Marshal(event)
				if err != nil {
					p.logger.Errorf("Erro ao serializar evento: %v", err)
					p.incrementErrorCount()
					continue
				}
				
				jsonLines = append(jsonLines, jsonData)
				
				// Retorna evento para o pool
				p.pools.PutRunRevealEvent(event)
			}
			
			// Envia para próximo stage
			select {
			case p.writeChan <- &WriteItem{
				BatchID:   item.BatchID,
				JSONLines: jsonLines,
			}:
			case <-p.ctx.Done():
				return
			}
			
			// Atualiza métricas
			p.metrics.mu.Lock()
			p.metrics.ProcessedEvents += int64(len(jsonLines))
			p.metrics.mu.Unlock()
			
		case <-p.ctx.Done():
			return
		}
	}
}

// writeStage executa o stage de escrita
func (p *Pipeline) writeStage() {
	defer p.wg.Done()
	defer p.logger.Debug("WriteStage finalizado")

	p.logger.Debug("WriteStage iniciado")

	// Abre arquivo para escrita
	file, err := os.OpenFile(p.config.OutputFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		p.logger.Errorf("Erro ao abrir arquivo de saída %s: %v", p.config.OutputFile, err)
		return
	}
	defer file.Close()

	// Buffer para escrita eficiente
	writer := bufio.NewWriter(file)
	defer writer.Flush()

	p.logger.Infof("Arquivo de saída aberto: %s", p.config.OutputFile)

	for {
		select {
		case item, ok := <-p.writeChan:
			if !ok {
				p.logger.Debug("Canal de escrita fechado - finalizando writeStage")
				return
			}

			// Escreve cada linha JSON no arquivo
			for _, jsonLine := range item.JSONLines {
				if _, err := writer.Write(jsonLine); err != nil {
					p.logger.Errorf("Erro ao escrever linha: %v", err)
					continue
				}
				if _, err := writer.WriteString("\n"); err != nil {
					p.logger.Errorf("Erro ao escrever quebra de linha: %v", err)
					continue
				}
			}

			// Força flush periodicamente para não perder dados
			if err := writer.Flush(); err != nil {
				p.logger.Errorf("Erro ao fazer flush: %v", err)
			}

			p.logger.Debugf("Batch %d escrito com %d eventos", item.BatchID, len(item.JSONLines))

			// Atualiza métricas
			p.metrics.mu.Lock()
			p.metrics.ProcessedBatches++
			p.metrics.mu.Unlock()

		case <-p.ctx.Done():
			p.logger.Debug("Contexto cancelado - finalizando writeStage")
			return
		}
	}
}

// incrementErrorCount incrementa contador de erros
func (p *Pipeline) incrementErrorCount() {
	p.metrics.mu.Lock()
	p.metrics.ErrorCount++
	p.metrics.mu.Unlock()
}

// GetMetrics retorna métricas do pipeline
func (p *Pipeline) GetMetrics() PipelineMetrics {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()
	
	metrics := *p.metrics
	
	// Calcula throughput se pipeline ainda está rodando
	if !metrics.EndTime.IsZero() {
		duration := metrics.EndTime.Sub(metrics.StartTime).Seconds()
		if duration > 0 {
			metrics.ProcessThroughput = float64(metrics.ProcessedEvents) / duration
		}
	}
	
	return metrics
}
