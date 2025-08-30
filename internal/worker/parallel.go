package worker

import (
	"context"
	"runtime"
	"sync"
	"time"

	"run-reveal-logging-worker/internal/models"

	"github.com/sirupsen/logrus"
)

// WorkerPool representa um pool de workers para processamento paralelo
type WorkerPool struct {
	workers    int
	jobQueue   chan Job
	resultChan chan Result
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	logger     *logrus.Logger
}

// Job representa um trabalho a ser processado
type Job interface {
	Process() Result
	GetID() string
}

// Result representa o resultado de um trabalho
type Result interface {
	GetID() string
	GetError() error
	IsSuccess() bool
}

// EventConversionJob representa um job de conversão de evento
type EventConversionJob struct {
	ID           string
	Event        *models.KeycloakEvent
	Pools        *ObjectPools
	ConvertFunc  func(*models.KeycloakEvent, *models.RunRevealEvent) error
}

// EventConversionResult representa o resultado da conversão
type EventConversionResult struct {
	ID            string
	ConvertedEvent *models.RunRevealEvent
	Error         error
}

// Process implementa a interface Job
func (j *EventConversionJob) Process() Result {
	// Obtém evento reutilizável do pool
	runRevealEvent := j.Pools.GetRunRevealEvent()
	
	// Converte o evento
	err := j.ConvertFunc(j.Event, runRevealEvent)
	if err != nil {
		j.Pools.PutRunRevealEvent(runRevealEvent)
		return &EventConversionResult{
			ID:    j.ID,
			Error: err,
		}
	}
	
	return &EventConversionResult{
		ID:             j.ID,
		ConvertedEvent: runRevealEvent,
		Error:          nil,
	}
}

// GetID implementa a interface Job
func (j *EventConversionJob) GetID() string {
	return j.ID
}

// GetID implementa a interface Result
func (r *EventConversionResult) GetID() string {
	return r.ID
}

// GetError implementa a interface Result
func (r *EventConversionResult) GetError() error {
	return r.Error
}

// IsSuccess implementa a interface Result
func (r *EventConversionResult) IsSuccess() bool {
	return r.Error == nil
}

// NewWorkerPool cria um novo pool de workers
func NewWorkerPool(workers int, bufferSize int, logger *logrus.Logger) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &WorkerPool{
		workers:    workers,
		jobQueue:   make(chan Job, bufferSize),
		resultChan: make(chan Result, bufferSize),
		ctx:        ctx,
		cancel:     cancel,
		logger:     logger,
	}
}

// Start inicia o pool de workers
func (wp *WorkerPool) Start() {
	wp.logger.Infof("Iniciando worker pool com %d workers", wp.workers)
	
	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

// Stop para o pool de workers
func (wp *WorkerPool) Stop() {
	wp.logger.Info("Parando worker pool...")
	wp.cancel()
	close(wp.jobQueue)
	wp.wg.Wait()
	close(wp.resultChan)
	wp.logger.Info("Worker pool parado")
}

// Submit submete um job para processamento
func (wp *WorkerPool) Submit(job Job) bool {
	select {
	case wp.jobQueue <- job:
		return true
	case <-wp.ctx.Done():
		return false
	default:
		// Canal cheio, não bloqueia
		return false
	}
}

// GetResult obtém um resultado processado
func (wp *WorkerPool) GetResult() (Result, bool) {
	select {
	case result := <-wp.resultChan:
		return result, true
	case <-wp.ctx.Done():
		return nil, false
	default:
		return nil, false
	}
}

// GetResultBlocking obtém um resultado processado (bloqueante)
func (wp *WorkerPool) GetResultBlocking() (Result, bool) {
	select {
	case result := <-wp.resultChan:
		return result, true
	case <-wp.ctx.Done():
		return nil, false
	}
}

// worker é a função executada por cada worker
func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()
	
	wp.logger.Debugf("Worker %d iniciado", id)
	
	for {
		select {
		case job, ok := <-wp.jobQueue:
			if !ok {
				wp.logger.Debugf("Worker %d finalizando - canal fechado", id)
				return
			}
			
			// Processa o job
			start := time.Now()
			result := job.Process()
			duration := time.Since(start)
			
			// Log de performance em debug
			if wp.logger.Level == logrus.DebugLevel {
				wp.logger.Debugf("Worker %d processou job %s em %v", id, job.GetID(), duration)
			}
			
			// Envia resultado
			select {
			case wp.resultChan <- result:
			case <-wp.ctx.Done():
				wp.logger.Debugf("Worker %d finalizando - contexto cancelado", id)
				return
			}
			
		case <-wp.ctx.Done():
			wp.logger.Debugf("Worker %d finalizando - contexto cancelado", id)
			return
		}
	}
}

// GetStats retorna estatísticas do worker pool
func (wp *WorkerPool) GetStats() WorkerPoolStats {
	return WorkerPoolStats{
		Workers:           wp.workers,
		JobQueueLength:    len(wp.jobQueue),
		ResultQueueLength: len(wp.resultChan),
		JobQueueCapacity:  cap(wp.jobQueue),
		ResultQueueCapacity: cap(wp.resultChan),
	}
}

// WorkerPoolStats representa estatísticas do worker pool
type WorkerPoolStats struct {
	Workers             int `json:"workers"`
	JobQueueLength      int `json:"job_queue_length"`
	ResultQueueLength   int `json:"result_queue_length"`
	JobQueueCapacity    int `json:"job_queue_capacity"`
	ResultQueueCapacity int `json:"result_queue_capacity"`
}

// ResourceMonitor monitora recursos do sistema
type ResourceMonitor struct {
	maxMemoryMB     int
	maxCPUPercent   float64
	checkInterval   time.Duration
	logger          *logrus.Logger
	ctx             context.Context
	cancel          context.CancelFunc
	resourceCallback func(ResourceStats)
}

// ResourceStats representa estatísticas de recursos
type ResourceStats struct {
	MemoryUsageMB   float64 `json:"memory_usage_mb"`
	CPUUsagePercent float64 `json:"cpu_usage_percent"`
	NumGoroutines   int     `json:"num_goroutines"`
	IsOverLimit     bool    `json:"is_over_limit"`
}

// NewResourceMonitor cria um novo monitor de recursos
func NewResourceMonitor(maxMemoryMB int, maxCPUPercent float64, checkInterval time.Duration, logger *logrus.Logger) *ResourceMonitor {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &ResourceMonitor{
		maxMemoryMB:   maxMemoryMB,
		maxCPUPercent: maxCPUPercent,
		checkInterval: checkInterval,
		logger:        logger,
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start inicia o monitoramento de recursos
func (rm *ResourceMonitor) Start(callback func(ResourceStats)) {
	rm.resourceCallback = callback
	go rm.monitor()
}

// Stop para o monitoramento de recursos
func (rm *ResourceMonitor) Stop() {
	rm.cancel()
}

// monitor executa o loop de monitoramento
func (rm *ResourceMonitor) monitor() {
	ticker := time.NewTicker(rm.checkInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			stats := rm.getResourceStats()
			if rm.resourceCallback != nil {
				rm.resourceCallback(stats)
			}
			
		case <-rm.ctx.Done():
			return
		}
	}
}

// getResourceStats coleta estatísticas de recursos
func (rm *ResourceMonitor) getResourceStats() ResourceStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	memoryUsageMB := float64(m.Alloc) / 1024 / 1024
	numGoroutines := runtime.NumGoroutine()
	
	// CPU usage seria implementado com bibliotecas específicas
	// Por simplicidade, vamos usar uma estimativa baseada em goroutines
	cpuUsagePercent := float64(numGoroutines) / 100.0 * 10.0 // Estimativa simples
	
	isOverLimit := memoryUsageMB > float64(rm.maxMemoryMB) || cpuUsagePercent > rm.maxCPUPercent
	
	return ResourceStats{
		MemoryUsageMB:   memoryUsageMB,
		CPUUsagePercent: cpuUsagePercent,
		NumGoroutines:   numGoroutines,
		IsOverLimit:     isOverLimit,
	}
}
