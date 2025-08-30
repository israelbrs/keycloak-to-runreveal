package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"run-reveal-logging-worker/internal/database"
	"run-reveal-logging-worker/internal/models"

	"github.com/sirupsen/logrus"
)

// DayProcessor gerencia o processamento paralelo de múltiplos dias
type DayProcessor struct {
	// Configurações
	maxConcurrentDays int
	outputDir         string
	logger            *logrus.Logger
	
	// Componentes
	db     *database.DB
	pools  *ObjectPools
	
	// Controle de concorrência
	semaphore chan struct{}
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	
	// Métricas
	metrics *DayProcessorMetrics
	mu      sync.RWMutex
	
	// Função de conversão
	convertFunc func(*models.KeycloakEvent, *models.RunRevealEvent) error
}

// DayProcessorMetrics contém métricas do processamento de dias
type DayProcessorMetrics struct {
	TotalDays       int                    `json:"total_days"`
	ProcessedDays   int                    `json:"processed_days"`
	FailedDays      int                    `json:"failed_days"`
	ActiveDays      int                    `json:"active_days"`
	StartTime       time.Time              `json:"start_time"`
	EndTime         time.Time              `json:"end_time"`
	DayResults      map[string]*DayResult  `json:"day_results"`
	TotalEvents     int64                  `json:"total_events"`
	ProcessedEvents int64                  `json:"processed_events"`
}

// DayResult contém resultado do processamento de um dia
type DayResult struct {
	Date           string        `json:"date"`
	Status         string        `json:"status"` // "processing", "completed", "failed"
	EventsCount    int           `json:"events_count"`
	ProcessedCount int           `json:"processed_count"`
	ErrorCount     int           `json:"error_count"`
	StartTime      time.Time     `json:"start_time"`
	EndTime        time.Time     `json:"end_time"`
	Duration       time.Duration `json:"duration"`
	Error          string        `json:"error,omitempty"`
	FilePath       string        `json:"file_path"`
}

// DayJob representa um job de processamento de dia
type DayJob struct {
	Date      time.Time
	StartTime int64
	EndTime   int64
	DateStr   string
}

// NewDayProcessor cria um novo processador de dias
func NewDayProcessor(
	maxConcurrentDays int,
	outputDir string,
	db *database.DB,
	pools *ObjectPools,
	convertFunc func(*models.KeycloakEvent, *models.RunRevealEvent) error,
	logger *logrus.Logger,
) *DayProcessor {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &DayProcessor{
		maxConcurrentDays: maxConcurrentDays,
		outputDir:         outputDir,
		logger:            logger,
		db:                db,
		pools:             pools,
		convertFunc:       convertFunc,
		semaphore:         make(chan struct{}, maxConcurrentDays),
		ctx:               ctx,
		cancel:            cancel,
		metrics: &DayProcessorMetrics{
			StartTime:  time.Now(),
			DayResults: make(map[string]*DayResult),
		},
	}
}

// ProcessDays processa múltiplos dias em paralelo
func (dp *DayProcessor) ProcessDays(days []time.Time) error {
	dp.logger.Infof("Iniciando processamento paralelo de %d dias (máx %d simultâneos)", 
		len(days), dp.maxConcurrentDays)
	
	dp.mu.Lock()
	dp.metrics.TotalDays = len(days)
	dp.mu.Unlock()
	
	// Cria jobs para cada dia
	jobs := make([]*DayJob, 0, len(days))
	for _, day := range days {
		dateStr := day.Format("2006-01-02")
		startTime := day.Unix() * 1000
		endTime := time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 0, day.Location()).Unix() * 1000
		
		jobs = append(jobs, &DayJob{
			Date:      day,
			StartTime: startTime,
			EndTime:   endTime,
			DateStr:   dateStr,
		})
		
		// Inicializa resultado do dia
		dp.mu.Lock()
		dp.metrics.DayResults[dateStr] = &DayResult{
			Date:      dateStr,
			Status:    "pending",
			StartTime: time.Now(),
		}
		dp.mu.Unlock()
	}
	
	// Processa jobs em paralelo
	for _, job := range jobs {
		// Adquire semáforo (limita concorrência)
		select {
		case dp.semaphore <- struct{}{}:
		case <-dp.ctx.Done():
			return dp.ctx.Err()
		}
		
		dp.wg.Add(1)
		go dp.processDayJob(job)
	}
	
	// Espera todos os jobs terminarem
	dp.wg.Wait()
	
	dp.mu.Lock()
	dp.metrics.EndTime = time.Now()
	dp.mu.Unlock()
	
	dp.logger.Infof("Processamento paralelo concluído: %d dias processados, %d falharam", 
		dp.metrics.ProcessedDays, dp.metrics.FailedDays)
	
	return nil
}

// processDayJob processa um job de dia
func (dp *DayProcessor) processDayJob(job *DayJob) {
	defer dp.wg.Done()
	defer func() { <-dp.semaphore }() // Libera semáforo
	
	dp.logger.Infof("Iniciando processamento do dia %s", job.DateStr)
	
	// Atualiza status
	dp.updateDayStatus(job.DateStr, "processing")
	dp.incrementActiveDays(1)
	defer dp.incrementActiveDays(-1)
	
	// Conta eventos do dia
	totalEvents, err := dp.db.CountEventsByDateRange(job.StartTime, job.EndTime)
	if err != nil {
		dp.handleDayError(job.DateStr, fmt.Errorf("erro ao contar eventos: %w", err))
		return
	}
	
	if totalEvents == 0 {
		dp.logger.Debugf("Nenhum evento encontrado para o dia %s", job.DateStr)
		dp.completeDayProcessing(job.DateStr, 0, 0, 0)
		return
	}
	
	dp.updateDayEventCount(job.DateStr, totalEvents)
	
	// Decide estratégia de processamento baseada no tamanho
	var processedEvents int
	var errorCount int
	
	if totalEvents > 10000 { // Usa pipeline para dias com muitos eventos
		processedEvents, errorCount, err = dp.processDayWithPipeline(job, totalEvents)
	} else { // Usa processamento simples para dias pequenos
		processedEvents, errorCount, err = dp.processDaySimple(job, totalEvents)
	}
	
	if err != nil {
		dp.handleDayError(job.DateStr, err)
		return
	}
	
	dp.completeDayProcessing(job.DateStr, totalEvents, processedEvents, errorCount)
	dp.logger.Infof("Dia %s processado: %d/%d eventos, %d erros", 
		job.DateStr, processedEvents, totalEvents, errorCount)
}

// processDayWithPipeline processa um dia usando pipeline
func (dp *DayProcessor) processDayWithPipeline(job *DayJob, totalEvents int) (int, int, error) {
	dp.logger.Debugf("Processando dia %s com pipeline (%d eventos)", job.DateStr, totalEvents)
	
	// Configuração do pipeline
	config := &PipelineConfig{
		BufferSize:       100,
		FetchWorkers:     2,
		ProcessWorkers:   4,
		SerializeWorkers: 2,
		WriteWorkers:     1,
		StartTime:        job.StartTime,
		EndTime:          job.EndTime,
		BatchSize:        500,
		OutputFile:       dp.getOutputFilePath(job.DateStr),
		ConvertFunc:      dp.convertFunc,
	}
	
	// Cria e executa pipeline
	pipeline := NewPipeline(config, dp.db, dp.pools, dp.logger)
	
	err := pipeline.Start()
	if err != nil {
		return 0, 0, fmt.Errorf("erro ao iniciar pipeline: %w", err)
	}
	
	// Espera pipeline terminar
	pipeline.Wait()
	pipeline.Stop()
	
	// Obtém métricas
	metrics := pipeline.GetMetrics()
	
	return int(metrics.ProcessedEvents), int(metrics.ErrorCount), nil
}

// processDaySimple processa um dia usando método simples
func (dp *DayProcessor) processDaySimple(job *DayJob, totalEvents int) (int, int, error) {
	dp.logger.Debugf("Processando dia %s com método simples (%d eventos)", job.DateStr, totalEvents)
	
	// Implementação simplificada - processa em batches sequenciais
	batchSize := 500
	processedEvents := 0
	errorCount := 0
	
	for offset := 0; offset < totalEvents; offset += batchSize {
		select {
		case <-dp.ctx.Done():
			return processedEvents, errorCount, dp.ctx.Err()
		default:
		}
		
		events, err := dp.db.GetEventsByDateRange(job.StartTime, job.EndTime, batchSize, offset)
		if err != nil {
			return processedEvents, errorCount, fmt.Errorf("erro ao buscar eventos: %w", err)
		}
		
		// Processa eventos do batch
		for _, event := range events {
			runRevealEvent := dp.pools.GetRunRevealEvent()
			
			err := dp.convertFunc(event, runRevealEvent)
			if err != nil {
				errorCount++
				dp.logger.Errorf("Erro ao converter evento %s: %v", event.ID, err)
			} else {
				processedEvents++
			}
			
			dp.pools.PutRunRevealEvent(runRevealEvent)
		}
		
		// Atualiza progresso
		dp.updateDayProgress(job.DateStr, processedEvents)
	}
	
	return processedEvents, errorCount, nil
}

// Métodos auxiliares para atualização de métricas
func (dp *DayProcessor) updateDayStatus(dateStr, status string) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	
	if result, exists := dp.metrics.DayResults[dateStr]; exists {
		result.Status = status
		if status == "processing" {
			result.StartTime = time.Now()
		}
	}
}

func (dp *DayProcessor) updateDayEventCount(dateStr string, count int) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	
	if result, exists := dp.metrics.DayResults[dateStr]; exists {
		result.EventsCount = count
	}
	
	dp.metrics.TotalEvents += int64(count)
}

func (dp *DayProcessor) updateDayProgress(dateStr string, processed int) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	
	if result, exists := dp.metrics.DayResults[dateStr]; exists {
		result.ProcessedCount = processed
	}
}

func (dp *DayProcessor) completeDayProcessing(dateStr string, total, processed, errors int) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	
	if result, exists := dp.metrics.DayResults[dateStr]; exists {
		result.Status = "completed"
		result.EventsCount = total
		result.ProcessedCount = processed
		result.ErrorCount = errors
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(result.StartTime)
		result.FilePath = dp.getOutputFilePath(dateStr)
	}
	
	dp.metrics.ProcessedDays++
	dp.metrics.ProcessedEvents += int64(processed)
}

func (dp *DayProcessor) handleDayError(dateStr string, err error) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	
	if result, exists := dp.metrics.DayResults[dateStr]; exists {
		result.Status = "failed"
		result.Error = err.Error()
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(result.StartTime)
	}
	
	dp.metrics.FailedDays++
	dp.logger.Errorf("Erro ao processar dia %s: %v", dateStr, err)
}

func (dp *DayProcessor) incrementActiveDays(delta int) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	dp.metrics.ActiveDays += delta
}

func (dp *DayProcessor) getOutputFilePath(dateStr string) string {
	filename := fmt.Sprintf("keycloak-events-%s.jsonl", dateStr)
	return filepath.Join(dp.outputDir, filename)
}

// GetMetrics retorna métricas do processador
func (dp *DayProcessor) GetMetrics() DayProcessorMetrics {
	dp.mu.RLock()
	defer dp.mu.RUnlock()
	return *dp.metrics
}

// Stop para o processador
func (dp *DayProcessor) Stop() {
	dp.cancel()
}
