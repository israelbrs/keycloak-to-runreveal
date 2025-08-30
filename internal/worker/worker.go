package worker

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"run-reveal-logging-worker/internal/config"
	"run-reveal-logging-worker/internal/database"
	"run-reveal-logging-worker/internal/models"

	"github.com/sirupsen/logrus"
)

// Worker representa o worker principal
type Worker struct {
	db            *database.DB
	config        *config.Config
	logger        *logrus.Logger
	pools         *ObjectPools
	checkpointMgr *CheckpointManager
}

// MemoryStats representa as estatísticas de memória
type MemoryStats struct {
	AllocMB      float64 `json:"alloc_mb"`
	TotalAllocMB float64 `json:"total_alloc_mb"`
	SysMB        float64 `json:"sys_mb"`
	NumGC        uint32  `json:"num_gc"`
	HeapAllocMB  float64 `json:"heap_alloc_mb"`
	HeapSysMB    float64 `json:"heap_sys_mb"`
}

// New cria um novo worker
func New(db *database.DB, cfg *config.Config, logger *logrus.Logger) *Worker {
	// Configura checkpoint manager
	checkpointFile := cfg.Worker.CheckpointFile
	if checkpointFile == "" {
		checkpointFile = filepath.Join(cfg.Worker.OutputDir, "checkpoint.json")
	}

	worker := &Worker{
		db:            db,
		config:        cfg,
		logger:        logger,
		pools:         NewObjectPools(),
		checkpointMgr: NewCheckpointManager(checkpointFile, logger),
	}

	// Configura o garbage collector para otimizar uso de memória
	worker.configureGC()

	return worker
}

// getMemoryStats coleta estatísticas de memória
func (w *Worker) getMemoryStats() MemoryStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return MemoryStats{
		AllocMB:      float64(m.Alloc) / 1024 / 1024,
		TotalAllocMB: float64(m.TotalAlloc) / 1024 / 1024,
		SysMB:        float64(m.Sys) / 1024 / 1024,
		NumGC:        m.NumGC,
		HeapAllocMB:  float64(m.HeapAlloc) / 1024 / 1024,
		HeapSysMB:    float64(m.HeapSys) / 1024 / 1024,
	}
}

// logMemoryStats registra as estatísticas de memória nos logs
func (w *Worker) logMemoryStats(context string) {
	if !w.config.Worker.MemoryMonitoring {
		return
	}

	stats := w.getMemoryStats()
	w.logger.WithFields(logrus.Fields{
		"context":        context,
		"alloc_mb":       fmt.Sprintf("%.2f", stats.AllocMB),
		"total_alloc_mb": fmt.Sprintf("%.2f", stats.TotalAllocMB),
		"sys_mb":         fmt.Sprintf("%.2f", stats.SysMB),
		"heap_alloc_mb":  fmt.Sprintf("%.2f", stats.HeapAllocMB),
		"heap_sys_mb":    fmt.Sprintf("%.2f", stats.HeapSysMB),
		"num_gc":         stats.NumGC,
	}).Info("Estatísticas de memória")
}

// forceGC força a coleta de lixo e registra o resultado
func (w *Worker) forceGC(context string) {
	if !w.config.Worker.MemoryMonitoring {
		runtime.GC() // Ainda executa GC, mas não loga
		return
	}

	beforeStats := w.getMemoryStats()
	runtime.GC()
	afterStats := w.getMemoryStats()

	w.logger.WithFields(logrus.Fields{
		"context":         context,
		"before_alloc_mb": fmt.Sprintf("%.2f", beforeStats.AllocMB),
		"after_alloc_mb":  fmt.Sprintf("%.2f", afterStats.AllocMB),
		"freed_mb":        fmt.Sprintf("%.2f", beforeStats.AllocMB-afterStats.AllocMB),
		"gc_runs":         afterStats.NumGC - beforeStats.NumGC + 1,
	}).Info("Coleta de lixo executada")
}

// checkMemoryUsage verifica se o uso de memória está alto e alerta
func (w *Worker) checkMemoryUsage(context string) {
	if !w.config.Worker.MemoryMonitoring {
		return
	}

	stats := w.getMemoryStats()

	// Alerta se uso de memória heap > 500MB
	if stats.HeapAllocMB > 500 {
		w.logger.WithFields(logrus.Fields{
			"context":       context,
			"heap_alloc_mb": fmt.Sprintf("%.2f", stats.HeapAllocMB),
			"alloc_mb":      fmt.Sprintf("%.2f", stats.AllocMB),
		}).Warn("Alto uso de memória detectado")
	}

	// Alerta crítico se uso de memória heap > 1GB
	if stats.HeapAllocMB > 1024 {
		w.logger.WithFields(logrus.Fields{
			"context":       context,
			"heap_alloc_mb": fmt.Sprintf("%.2f", stats.HeapAllocMB),
			"alloc_mb":      fmt.Sprintf("%.2f", stats.AllocMB),
		}).Error("Uso crítico de memória detectado - forçando coleta de lixo")

		// Força GC em caso crítico
		w.forceGC(fmt.Sprintf("emergencia_%s", context))
	}
}

// Start inicia o worker
func (w *Worker) Start() error {
	w.logger.Info("Iniciando worker de logging do RunReveal")

	// Log de memória inicial
	w.logMemoryStats("inicialização")

	// Cria o diretório de saída se não existir
	if err := os.MkdirAll(w.config.Worker.OutputDir, 0755); err != nil {
		return fmt.Errorf("erro ao criar diretório de saída: %w", err)
	}

	// Executa o processamento inicial apenas se não estiver no modo TODAY_ONLY
	if w.config.Worker.TodayOnlyMode {
		w.logger.Info("Modo TODAY_ONLY ativado - processando apenas eventos de hoje")
		// Processa apenas o dia atual na inicialização
		if err := w.processTodayEvents(); err != nil {
			w.logger.Errorf("Erro no processamento inicial do dia atual: %v", err)
		}
	} else {
		// Executa o processamento inicial completo
		if err := w.processAllDays(); err != nil {
			w.logger.Errorf("Erro no processamento inicial: %v", err)
		}
	}

	// Inicia o loop principal
	// Usa intervalo específico para modo incremental se configurado
	interval := w.config.Worker.WorkerInterval
	if w.config.Worker.TodayOnlyMode && w.config.Worker.IncrementalMode && w.config.Worker.IncrementalInterval > 0 {
		interval = w.config.Worker.IncrementalInterval
		w.logger.WithField("interval", interval).Info("Usando intervalo específico para modo incremental")
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Log informativo sobre o modo de execução
	if w.config.Worker.TodayOnlyMode && w.config.Worker.IncrementalMode {
		w.logger.WithFields(logrus.Fields{
			"mode":     "incremental_continuous",
			"interval": interval,
		}).Info("Worker iniciado em modo contínuo incremental")
	} else {
		w.logger.WithFields(logrus.Fields{
			"mode":     "standard_continuous",
			"interval": interval,
		}).Info("Worker iniciado em modo contínuo padrão")
	}

	for {
		select {
		case <-ticker.C:
			// Log de memória antes do processamento
			w.logMemoryStats("antes_processamento")

			// Log de início da iteração
			iterationStart := time.Now()
			if w.config.Worker.TodayOnlyMode && w.config.Worker.IncrementalMode {
				w.logger.Info("Iniciando iteração incremental...")
			} else {
				w.logger.Info("Iniciando iteração de processamento...")
			}

			if w.config.Worker.TodayOnlyMode {
				if err := w.processTodayEvents(); err != nil {
					w.logger.Errorf("Erro ao processar eventos de hoje: %v", err)
				} else {
					iterationDuration := time.Since(iterationStart)
					w.logger.WithField("duration", iterationDuration).Info("Iteração concluída com sucesso")
				}
			} else {
				if err := w.processRecentEvents(); err != nil {
					w.logger.Errorf("Erro ao processar eventos recentes: %v", err)
				} else {
					iterationDuration := time.Since(iterationStart)
					w.logger.WithField("duration", iterationDuration).Info("Iteração concluída com sucesso")
				}
			}

			// Log de memória após o processamento
			w.logMemoryStats("após_processamento")

			// Verifica uso de memória
			w.checkMemoryUsage("fim_ciclo_processamento")

			// Força coleta de lixo após processamento para liberar memória
			w.forceGC("fim_ciclo_processamento")
		}
	}
}

// processAllDays processa todos os dias com eventos
func (w *Worker) processAllDays() error {
	w.logger.Info("Iniciando processamento de todos os dias")

	// Busca o primeiro e último evento
	oldestTime, err := w.db.GetOldestEventTime()
	if err != nil {
		return fmt.Errorf("erro ao buscar evento mais antigo: %w", err)
	}

	latestTime, err := w.db.GetLatestEventTime()
	if err != nil {
		return fmt.Errorf("erro ao buscar evento mais recente: %w", err)
	}

	if oldestTime == 0 || latestTime == 0 {
		w.logger.Info("Nenhum evento encontrado no banco de dados")
		return nil
	}

	// Converte para time.Time no timezone configurado
	startDate := time.Unix(oldestTime/1000, 0).In(w.config.Worker.Timezone)
	endDate := time.Unix(latestTime/1000, 0).In(w.config.Worker.Timezone)

	// Processa dia por dia
	currentDate := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, w.config.Worker.Timezone)
	endDateTruncated := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, w.config.Worker.Timezone)

	for currentDate.Before(endDateTruncated) || currentDate.Equal(endDateTruncated) {
		if err := w.processDayEvents(currentDate); err != nil {
			w.logger.Errorf("Erro ao processar eventos do dia %s: %v", currentDate.Format("2006-01-02"), err)
		}
		currentDate = currentDate.AddDate(0, 0, 1)
	}

	w.logger.Info("Processamento de todos os dias concluído")
	return nil
}

// processRecentEvents processa eventos recentes (último dia)
func (w *Worker) processRecentEvents() error {
	w.logger.Info("Processando eventos recentes")

	// Processa o dia atual e o anterior
	now := time.Now().In(w.config.Worker.Timezone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, w.config.Worker.Timezone)
	yesterday := today.AddDate(0, 0, -1)

	if err := w.processDayEvents(yesterday); err != nil {
		w.logger.Errorf("Erro ao processar eventos de ontem: %v", err)
	}

	if err := w.processDayEvents(today); err != nil {
		w.logger.Errorf("Erro ao processar eventos de hoje: %v", err)
	}

	return nil
}

// processTodayEvents processa apenas os eventos de hoje
func (w *Worker) processTodayEvents() error {
	w.logger.Info("Processando eventos de hoje")

	// Verifica se deve usar processamento incremental
	if w.config.Worker.IncrementalMode {
		return w.processTodayEventsIncremental()
	}

	// Processamento tradicional (dia completo)
	now := time.Now().In(w.config.Worker.Timezone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, w.config.Worker.Timezone)

	// Verifica se deve usar processamento paralelo para today_only_mode
	if w.shouldUseParallelProcessingForToday() {
		return w.processTodayEventsParallel(today)
	}

	// Fallback para processamento sequencial
	if err := w.processDayEvents(today); err != nil {
		w.logger.Errorf("Erro ao processar eventos de hoje: %v", err)
		return err
	}

	return nil
}

// processTodayEventsIncremental processa eventos de hoje de forma incremental
func (w *Worker) processTodayEventsIncremental() error {
	w.logger.Info("Processando eventos de hoje (modo incremental)")

	// Calcula intervalo de tempo para processamento incremental
	maxLookbackHours := w.config.Worker.MaxLookbackHours
	if maxLookbackHours == 0 {
		maxLookbackHours = 24 // Padrão: máximo 24 horas para trás
	}

	startTime, endTime, isIncremental, err := w.checkpointMgr.GetIncrementalTimeRange(
		w.config.Worker.Timezone,
		maxLookbackHours,
	)
	if err != nil {
		return fmt.Errorf("erro ao calcular intervalo incremental: %w", err)
	}

	// Se não há trabalho a fazer
	if isIncremental && startTime == 0 && endTime == 0 {
		w.logger.Info("Nenhum novo evento para processar")
		return nil
	}

	// Conta eventos no intervalo
	totalEvents, err := w.db.CountEventsByDateRange(startTime, endTime)
	if err != nil {
		return fmt.Errorf("erro ao contar eventos: %w", err)
	}

	if totalEvents == 0 {
		w.logger.Info("Nenhum evento encontrado no intervalo")
		// Atualiza checkpoint mesmo sem eventos
		now := time.Now().In(w.config.Worker.Timezone)
		today := now.Format("2006-01-02")
		checkpoint := w.checkpointMgr.CreateCheckpoint(today, now.Unix()*1000, 0)
		return w.checkpointMgr.SaveCheckpoint(checkpoint)
	}

	w.logger.WithFields(logrus.Fields{
		"start_time":   startTime,
		"end_time":     endTime,
		"total_events": totalEvents,
		"incremental":  isIncremental,
	}).Info("Iniciando processamento incremental")

	// Processa eventos e obtém timestamp do último evento processado
	processedEvents, lastEventTime, err := w.processEventsInTimeRangeWithTimestamp(startTime, endTime, totalEvents)
	if err != nil {
		return fmt.Errorf("erro ao processar eventos: %w", err)
	}

	// Atualiza checkpoint
	now := time.Now().In(w.config.Worker.Timezone)
	today := now.Format("2006-01-02")

	// Determina o timestamp para o checkpoint
	checkpointTime := endTime // Padrão: agora
	if lastEventTime > 0 {
		checkpointTime = lastEventTime // Usa timestamp do último evento processado
	}

	// Carrega checkpoint existente ou cria novo
	checkpoint, err := w.checkpointMgr.LoadCheckpoint()
	if err != nil {
		w.logger.Warnf("Erro ao carregar checkpoint: %v, criando novo", err)
		checkpoint = w.checkpointMgr.CreateCheckpoint(today, checkpointTime, int64(processedEvents))
	} else if checkpoint == nil {
		checkpoint = w.checkpointMgr.CreateCheckpoint(today, checkpointTime, int64(processedEvents))
	} else {
		w.checkpointMgr.UpdateCheckpoint(checkpoint, checkpointTime, int64(processedEvents))
		checkpoint.Date = today // Atualiza data se necessário
	}

	// Salva checkpoint
	if err := w.checkpointMgr.SaveCheckpoint(checkpoint); err != nil {
		w.logger.Errorf("Erro ao salvar checkpoint: %v", err)
		// Não retorna erro para não interromper o processamento
	}

	w.logger.WithFields(logrus.Fields{
		"processed_events": processedEvents,
		"total_events":     totalEvents,
		"checkpoint_time":  checkpoint.LastProcessedTime,
	}).Info("Processamento incremental concluído")

	return nil
}

// processEventsInTimeRange processa eventos em um intervalo de tempo específico
func (w *Worker) processEventsInTimeRange(startTime, endTime int64, totalEvents int) (int, error) {
	// Por enquanto, sempre usa processamento sequencial para modo incremental
	// O pipeline ainda tem problemas de sincronização que precisam ser resolvidos
	w.logger.WithFields(logrus.Fields{
		"strategy":     "sequential_incremental",
		"total_events": totalEvents,
	}).Info("Processando intervalo de tempo")

	processedEvents, _, err := w.processTimeRangeSequentialWithTimestamp(startTime, endTime, totalEvents)
	return processedEvents, err
}

// processEventsInTimeRangeWithTimestamp processa eventos e retorna timestamp do último evento
func (w *Worker) processEventsInTimeRangeWithTimestamp(startTime, endTime int64, totalEvents int) (int, int64, error) {
	// Por enquanto, sempre usa processamento sequencial para modo incremental
	w.logger.WithFields(logrus.Fields{
		"strategy":     "sequential_incremental",
		"total_events": totalEvents,
	}).Info("Processando intervalo de tempo")

	return w.processTimeRangeSequentialWithTimestamp(startTime, endTime, totalEvents)
}

// processTimeRangeWithPipeline processa intervalo usando pipeline
func (w *Worker) processTimeRangeWithPipeline(startTime, endTime int64, totalEvents int) (int, error) {
	w.logger.WithField("strategy", "pipeline").Info("Processando intervalo com pipeline")

	// Configuração do pipeline para intervalo específico
	config := &PipelineConfig{
		BufferSize:       w.config.Worker.Parallelism.PipelineBufferSize,
		FetchWorkers:     w.config.Worker.Parallelism.FetchWorkers,
		ProcessWorkers:   w.config.Worker.Parallelism.ProcessWorkers,
		SerializeWorkers: w.config.Worker.Parallelism.SerializeWorkers,
		WriteWorkers:     w.config.Worker.Parallelism.WriteWorkers,
		StartTime:        startTime,
		EndTime:          endTime,
		BatchSize:        w.config.Worker.BatchSize,
		OutputFile:       w.getIncrementalOutputFile(),
		ConvertFunc:      w.convertToRunRevealWithPool,
	}

	// Cria e executa pipeline
	pipeline := NewPipeline(config, w.db, w.pools, w.logger)

	err := pipeline.Start()
	if err != nil {
		return 0, fmt.Errorf("erro ao iniciar pipeline: %w", err)
	}

	// Espera pipeline terminar
	pipeline.Wait()
	pipeline.Stop()

	// Obtém métricas
	metrics := pipeline.GetMetrics()

	return int(metrics.ProcessedEvents), nil
}

// processTimeRangeWithWorkerPools processa intervalo usando worker pools
func (w *Worker) processTimeRangeWithWorkerPools(startTime, endTime int64, totalEvents int) (int, error) {
	w.logger.WithField("strategy", "worker_pools").Info("Processando intervalo com worker pools")

	// Implementação similar ao método existente, mas para intervalo específico
	// Por simplicidade, vou usar processamento sequencial por enquanto
	return w.processTimeRangeSequential(startTime, endTime, totalEvents)
}

// processTimeRangeSequential processa intervalo sequencialmente
func (w *Worker) processTimeRangeSequential(startTime, endTime int64, totalEvents int) (int, error) {
	processedEvents, _, err := w.processTimeRangeSequentialWithTimestamp(startTime, endTime, totalEvents)
	return processedEvents, err
}

// processTimeRangeSequentialWithTimestamp processa intervalo e retorna timestamp do último evento
func (w *Worker) processTimeRangeSequentialWithTimestamp(startTime, endTime int64, totalEvents int) (int, int64, error) {
	w.logger.WithField("strategy", "sequential").Info("Processando intervalo sequencialmente")

	batchSize := w.config.Worker.BatchSize
	processedEvents := 0
	lastEventTime := int64(0)

	// Abre arquivo para escrita incremental (append)
	outputFile := w.getIncrementalOutputFile()
	file, err := os.OpenFile(outputFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return 0, 0, fmt.Errorf("erro ao abrir arquivo de saída: %w", err)
	}
	defer file.Close()

	w.logger.Infof("Escrevendo eventos em: %s", outputFile)

	// Processa em batches
	for offset := 0; offset < totalEvents; offset += batchSize {
		events, err := w.db.GetEventsByDateRange(startTime, endTime, batchSize, offset)
		if err != nil {
			w.logger.Errorf("Erro ao buscar eventos: %v", err)
			continue
		}

		// Converte e escreve eventos
		for _, event := range events {
			runRevealEvent := w.pools.GetRunRevealEvent()

			err := w.convertToRunRevealWithPool(event, runRevealEvent)
			if err != nil {
				w.logger.Errorf("Erro ao converter evento %s: %v", event.ID, err)
				w.pools.PutRunRevealEvent(runRevealEvent)
				continue
			}

			// Serializa para JSON
			jsonData, err := json.Marshal(runRevealEvent)
			if err != nil {
				w.logger.Errorf("Erro ao serializar evento: %v", err)
				w.pools.PutRunRevealEvent(runRevealEvent)
				continue
			}

			// Escreve no arquivo
			if _, err := file.Write(jsonData); err != nil {
				w.logger.Errorf("Erro ao escrever evento: %v", err)
				w.pools.PutRunRevealEvent(runRevealEvent)
				continue
			}
			if _, err := file.WriteString("\n"); err != nil {
				w.logger.Errorf("Erro ao escrever quebra de linha: %v", err)
			}

			// Atualiza timestamp do último evento processado
			if event.EventTime > lastEventTime {
				lastEventTime = event.EventTime
			}

			w.pools.PutRunRevealEvent(runRevealEvent)
			processedEvents++
		}

		// Log de progresso
		if offset%5000 == 0 {
			w.logger.Debugf("Processados %d/%d eventos", processedEvents, totalEvents)
		}
	}

	w.logger.WithFields(logrus.Fields{
		"processed_events": processedEvents,
		"last_event_time":  lastEventTime,
	}).Debug("Processamento sequencial concluído")

	return processedEvents, lastEventTime, nil
}

// getIncrementalOutputFile retorna o caminho do arquivo para processamento incremental
func (w *Worker) getIncrementalOutputFile() string {
	now := time.Now().In(w.config.Worker.Timezone)
	dateStr := now.Format("2006-01-02")
	filename := fmt.Sprintf("keycloak-events-%s.jsonl", dateStr)
	return filepath.Join(w.config.Worker.OutputDir, filename)
}

// shouldUseParallelProcessingForToday verifica se deve usar paralelismo para today_only_mode
func (w *Worker) shouldUseParallelProcessingForToday() bool {
	todayConfig := w.config.Worker.Parallelism.TodayOnlyOptimizations

	// Verifica configuração específica para today_only_mode
	if !todayConfig.EnableParallelism {
		return false
	}

	// Se auto_select_strategy está desabilitado, usa configurações gerais
	if !todayConfig.AutoSelectStrategy {
		parallelism := w.config.Worker.Parallelism
		return parallelism.EnablePipeline ||
			parallelism.ProcessWorkers > 1 ||
			parallelism.FetchWorkers > 1 ||
			parallelism.SerializeWorkers > 1
	}

	// Auto select está habilitado - sempre usa paralelismo otimizado
	return true
}

// processTodayEventsParallel processa eventos de hoje usando paralelismo
func (w *Worker) processTodayEventsParallel(today time.Time) error {
	w.logger.Info("Processando eventos de hoje com paralelismo otimizado")

	// Conta eventos do dia para decidir estratégia
	startTime := today.Unix() * 1000
	endTime := time.Date(today.Year(), today.Month(), today.Day(), 23, 59, 59, 0, w.config.Worker.Timezone).Unix() * 1000

	totalEvents, err := w.db.CountEventsByDateRange(startTime, endTime)
	if err != nil {
		return fmt.Errorf("erro ao contar eventos de hoje: %w", err)
	}

	if totalEvents == 0 {
		w.logger.Info("Nenhum evento encontrado para hoje")
		return nil
	}

	w.logger.WithFields(logrus.Fields{
		"date":         today.Format("2006-01-02"),
		"total_events": totalEvents,
	}).Info("Iniciando processamento paralelo do dia atual")

	// Decide estratégia baseada no número de eventos e configurações
	todayConfig := w.config.Worker.Parallelism.TodayOnlyOptimizations

	if todayConfig.AutoSelectStrategy {
		// Seleção automática baseada em thresholds configurados
		if totalEvents >= todayConfig.MinEventsForPipeline && w.config.Worker.Parallelism.EnablePipeline {
			return w.processTodayWithPipeline(today, totalEvents)
		} else if totalEvents >= todayConfig.MinEventsForWorkers {
			return w.processTodayWithWorkerPools(today, totalEvents)
		} else {
			return w.processTodayOptimized(today, totalEvents)
		}
	} else {
		// Seleção manual baseada em configurações gerais
		if totalEvents > 1000 && w.config.Worker.Parallelism.EnablePipeline {
			return w.processTodayWithPipeline(today, totalEvents)
		} else if totalEvents > 100 {
			return w.processTodayWithWorkerPools(today, totalEvents)
		} else {
			return w.processTodayOptimized(today, totalEvents)
		}
	}
}

// processTodayWithPipeline processa hoje usando pipeline completo
func (w *Worker) processTodayWithPipeline(today time.Time, totalEvents int) error {
	w.logger.WithField("strategy", "pipeline").Info("Usando pipeline para processamento de hoje")

	startTime := today.Unix() * 1000
	endTime := time.Date(today.Year(), today.Month(), today.Day(), 23, 59, 59, 0, w.config.Worker.Timezone).Unix() * 1000

	// Configuração otimizada para today_only_mode
	config := &PipelineConfig{
		BufferSize:       w.config.Worker.Parallelism.PipelineBufferSize,
		FetchWorkers:     w.config.Worker.Parallelism.FetchWorkers,
		ProcessWorkers:   w.config.Worker.Parallelism.ProcessWorkers,
		SerializeWorkers: w.config.Worker.Parallelism.SerializeWorkers,
		WriteWorkers:     w.config.Worker.Parallelism.WriteWorkers,
		StartTime:        startTime,
		EndTime:          endTime,
		BatchSize:        w.config.Worker.BatchSize,
		OutputFile:       w.getOutputFilePath(today),
		ConvertFunc:      w.convertToRunRevealWithPool,
	}

	// Cria e executa pipeline
	pipeline := NewPipeline(config, w.db, w.pools, w.logger)

	err := pipeline.Start()
	if err != nil {
		return fmt.Errorf("erro ao iniciar pipeline para hoje: %w", err)
	}

	// Espera pipeline terminar
	pipeline.Wait()
	pipeline.Stop()

	// Log de métricas
	metrics := pipeline.GetMetrics()
	w.logger.WithFields(logrus.Fields{
		"processed_events": metrics.ProcessedEvents,
		"error_count":      metrics.ErrorCount,
		"duration":         time.Since(time.Now()).String(),
	}).Info("Pipeline de hoje concluído")

	return nil
}

// processTodayWithWorkerPools processa hoje usando worker pools simples
func (w *Worker) processTodayWithWorkerPools(today time.Time, totalEvents int) error {
	w.logger.WithField("strategy", "worker_pools").Info("Usando worker pools para processamento de hoje")

	startTime := today.Unix() * 1000
	endTime := time.Date(today.Year(), today.Month(), today.Day(), 23, 59, 59, 0, w.config.Worker.Timezone).Unix() * 1000

	// Cria worker pool para conversão
	todayConfig := w.config.Worker.Parallelism.TodayOnlyOptimizations
	numWorkers := todayConfig.OptimizedWorkers
	if numWorkers == 0 {
		numWorkers = w.config.Worker.Parallelism.ProcessWorkers
		if numWorkers == 0 {
			numWorkers = 2 // Padrão para today_only_mode
		}
	}

	pool := NewWorkerPool(numWorkers, totalEvents, w.logger)
	pool.Start()
	defer pool.Stop()

	// Processa em batches e submete jobs
	batchSize := todayConfig.MaxBatchSize
	if batchSize == 0 {
		batchSize = w.config.Worker.BatchSize
		if batchSize > 500 {
			batchSize = 500 // Limita para today_only_mode
		}
	}

	processedEvents := 0
	errorCount := 0

	for offset := 0; offset < totalEvents; offset += batchSize {
		events, err := w.db.GetEventsByDateRange(startTime, endTime, batchSize, offset)
		if err != nil {
			w.logger.Errorf("Erro ao buscar eventos: %v", err)
			continue
		}

		// Submete jobs para cada evento
		for i, event := range events {
			job := &EventConversionJob{
				ID:          fmt.Sprintf("today_%d_%d", offset, i),
				Event:       event,
				Pools:       w.pools,
				ConvertFunc: w.convertToRunRevealWithPool,
			}

			if !pool.Submit(job) {
				w.logger.Warn("Falha ao submeter job - pool cheio")
				break
			}
		}

		// Coleta resultados
		for i := 0; i < len(events); i++ {
			result, ok := pool.GetResultBlocking()
			if !ok {
				break
			}

			if result.IsSuccess() {
				processedEvents++
				// TODO: Escrever resultado em arquivo
			} else {
				errorCount++
				w.logger.Errorf("Erro no processamento: %v", result.GetError())
			}
		}
	}

	w.logger.WithFields(logrus.Fields{
		"processed_events": processedEvents,
		"error_count":      errorCount,
		"total_events":     totalEvents,
	}).Info("Worker pools de hoje concluído")

	return nil
}

// processTodayOptimized processa hoje com otimizações para poucos eventos
func (w *Worker) processTodayOptimized(today time.Time, totalEvents int) error {
	w.logger.WithField("strategy", "optimized").Info("Usando processamento otimizado para hoje")

	// Para poucos eventos, usa processamento sequencial otimizado
	// mas com object pools e métricas
	return w.processDayEvents(today)
}

// getOutputFilePath retorna o caminho do arquivo de saída para uma data
func (w *Worker) getOutputFilePath(date time.Time) string {
	dateStr := date.Format("2006-01-02")
	filename := fmt.Sprintf("keycloak-events-%s.jsonl", dateStr)
	return filepath.Join(w.config.Worker.OutputDir, filename)
}

// ProcessTodayEventsTest método público para testes
func (w *Worker) ProcessTodayEventsTest() error {
	return w.processTodayEvents()
}

// processDayEvents processa eventos de um dia específico
func (w *Worker) processDayEvents(date time.Time) error {
	dateStr := date.Format("2006-01-02")

	// Log de memória antes do processamento do dia
	w.logMemoryStats(fmt.Sprintf("antes_processar_dia_%s", dateStr))

	// Define o intervalo do dia
	startTime := date.Unix() * 1000 // Converte para milissegundos
	endTime := time.Date(date.Year(), date.Month(), date.Day(), 23, 59, 59, 0, w.config.Worker.Timezone).Unix() * 1000
	// Conta total de eventos do dia
	totalEvents, err := w.db.CountEventsByDateRange(startTime, endTime)
	if err != nil {
		return fmt.Errorf("erro ao contar eventos: %w", err)
	}

	if totalEvents == 0 {
		w.logger.Debugf("Nenhum evento encontrado para o dia %s", dateStr)
		return nil
	}

	w.logger.Infof("Processando %d eventos do dia %s", totalEvents, dateStr)

	// Nome do arquivo
	filename := fmt.Sprintf("keycloak-events-%s.jsonl", date.Format("2006-01-02"))
	filepath := filepath.Join(w.config.Worker.OutputDir, filename)

	// Cria ou sobrescreve o arquivo
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo %s: %w", filepath, err)
	}
	defer file.Close()

	// Cria buffer de escrita para melhor performance
	writer := bufio.NewWriterSize(file, 64*1024) // Buffer de 64KB
	defer func() {
		if flushErr := writer.Flush(); flushErr != nil {
			w.logger.Errorf("Erro ao fazer flush do buffer: %v", flushErr)
		}
	}()

	// Processa eventos em lotes
	offset := 0
	processedEvents := 0
	batchNumber := 0

	// Usa batch size menor para reduzir picos de memória
	effectiveBatchSize := w.config.Worker.BatchSize
	if effectiveBatchSize > 500 {
		effectiveBatchSize = 500 // Limita a 500 eventos por batch
	}

	for offset < totalEvents {
		batchNumber++
		var events []*models.KeycloakEvent
		events, err := w.db.GetEventsByDateRange(startTime, endTime, effectiveBatchSize, offset)
		if err != nil {
			return fmt.Errorf("erro ao buscar eventos: %w", err)
		}

		if len(events) == 0 {
			break
		}

		// Converte e escreve eventos usando pools
		for _, event := range events {
			// Obtém evento reutilizável do pool
			runRevealEvent := w.pools.GetRunRevealEvent()

			err := w.convertToRunRevealWithPool(event, runRevealEvent)
			if err != nil {
				w.logger.Errorf("Erro ao converter evento %s: %v", event.ID, err)
				w.pools.PutRunRevealEvent(runRevealEvent)
				continue
			}

			// Serializa para JSON
			jsonData, err := json.Marshal(runRevealEvent)
			if err != nil {
				w.logger.Errorf("Erro ao serializar evento %s: %v", event.ID, err)
				w.pools.PutRunRevealEvent(runRevealEvent)
				continue
			}

			// Escreve no buffer
			if _, err := writer.Write(jsonData); err != nil {
				w.pools.PutRunRevealEvent(runRevealEvent)
				return fmt.Errorf("erro ao escrever no buffer: %w", err)
			}
			if _, err := writer.WriteString("\n"); err != nil {
				w.pools.PutRunRevealEvent(runRevealEvent)
				return fmt.Errorf("erro ao escrever quebra de linha no buffer: %w", err)
			}

			// Retorna o evento para o pool
			w.pools.PutRunRevealEvent(runRevealEvent)
			processedEvents++
		}

		// Salva o tamanho do batch antes de limpar
		batchSize := len(events)

		// Limpa slice para liberar memória
		events = nil

		offset += batchSize
		w.logger.Debugf("Processados %d/%d eventos do dia %s (batch %d)", processedEvents, totalEvents, dateStr, batchNumber)

		// Log de memória a cada batch processado (apenas em debug)
		if w.logger.Level == logrus.DebugLevel {
			w.logMemoryStats(fmt.Sprintf("batch_%d_dia_%s", batchNumber, dateStr))
		}

		// Verifica uso de memória a cada batch
		w.checkMemoryUsage(fmt.Sprintf("batch_%d_dia_%s", batchNumber, dateStr))

		// Força flush do buffer a cada 3 batches para liberar memória
		if batchNumber%3 == 0 {
			if err := writer.Flush(); err != nil {
				w.logger.Errorf("Erro ao fazer flush do buffer no batch %d: %v", batchNumber, err)
			}
		}

		// Força GC a cada 5 batches ou se o batch for grande
		if batchNumber%5 == 0 || batchSize > 100 {
			runtime.GC()
		}
	}

	w.logger.Infof("Arquivo %s criado com %d eventos", filename, processedEvents)

	// Log de memória após processar o dia
	w.logMemoryStats(fmt.Sprintf("após_processar_dia_%s", dateStr))

	// Força coleta de lixo após processar um dia completo
	if totalEvents > w.config.Worker.BatchSize {
		w.forceGC(fmt.Sprintf("fim_processamento_dia_%s", dateStr))
	}

	return nil
}

// configureGC configura o garbage collector para otimizar uso de memória
func (w *Worker) configureGC() {
	// Define limite de memória para trigger do GC (50MB)
	debug.SetMemoryLimit(50 * 1024 * 1024)

	// Configura percentual de GC para ser mais agressivo
	// GOGC=50 significa que o GC roda quando a heap cresce 50% (padrão é 100%)
	debug.SetGCPercent(50)

	// Log das configurações
	w.logger.WithFields(logrus.Fields{
		"memory_limit_mb": 50,
		"gc_percent":      50,
	}).Info("Configurações de garbage collector aplicadas")
}

// convertToRunRevealWithPool converte um evento do Keycloak para o formato RunReveal usando pools
func (w *Worker) convertToRunRevealWithPool(ke *models.KeycloakEvent, runRevealEvent *models.RunRevealEvent) error {
	// Converte o timestamp do Keycloak (milissegundos) para time.Time
	runRevealEvent.EventTime = time.Unix(ke.EventTime/1000, (ke.EventTime%1000)*1000000)
	runRevealEvent.EventName = ke.Type
	runRevealEvent.EventID = ke.ID
	runRevealEvent.SrcIP = ke.IPAddress
	runRevealEvent.ServiceName = "keycloak"
	runRevealEvent.ReadOnly = true
	// Preenche o actor com informações do usuário e cliente
	if ke.UserID != "" {
		runRevealEvent.Actor["id"] = ke.UserID
	}
	if ke.Email != "" {
		runRevealEvent.Actor["email"] = ke.Email
	}
	if ke.Username != "" {
		runRevealEvent.Actor["username"] = ke.Username
	}
	if ke.ClientID != "" {
		runRevealEvent.Actor["client_id"] = ke.ClientID
	}
	if ke.SessionID != "" {
		runRevealEvent.Actor["session_id"] = ke.SessionID
	}
	return nil
}
