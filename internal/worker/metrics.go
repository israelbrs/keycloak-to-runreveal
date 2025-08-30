package worker

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sirupsen/logrus"
)

// MetricsCollector coleta e agrega métricas de performance
type MetricsCollector struct {
	mu     sync.RWMutex
	logger *logrus.Logger
	
	// Métricas gerais
	startTime time.Time
	
	// Contadores atômicos para thread-safety
	totalEvents       int64
	processedEvents   int64
	errorCount        int64
	totalBatches      int64
	processedBatches  int64
	
	// Métricas de throughput
	eventsPerSecond   float64
	batchesPerSecond  float64
	
	// Métricas de latência (em milissegundos)
	avgProcessingTime float64
	minProcessingTime float64
	maxProcessingTime float64
	
	// Métricas por componente
	componentMetrics map[string]*ComponentMetrics
	
	// Histórico para análise de tendências
	throughputHistory []ThroughputSnapshot
	maxHistorySize    int
	
	// Configurações
	reportInterval time.Duration
	stopReporting  chan struct{}
}

// ComponentMetrics métricas específicas de um componente
type ComponentMetrics struct {
	Name              string    `json:"name"`
	ProcessedItems    int64     `json:"processed_items"`
	ErrorCount        int64     `json:"error_count"`
	TotalTime         int64     `json:"total_time_ms"`
	AvgTime           float64   `json:"avg_time_ms"`
	MinTime           int64     `json:"min_time_ms"`
	MaxTime           int64     `json:"max_time_ms"`
	Throughput        float64   `json:"throughput_per_sec"`
	LastUpdate        time.Time `json:"last_update"`
}

// ThroughputSnapshot snapshot de throughput em um momento
type ThroughputSnapshot struct {
	Timestamp       time.Time `json:"timestamp"`
	EventsPerSecond float64   `json:"events_per_second"`
	BatchesPerSecond float64  `json:"batches_per_second"`
	ActiveWorkers   int       `json:"active_workers"`
	MemoryUsageMB   float64   `json:"memory_usage_mb"`
}

// PerformanceReport relatório completo de performance
type PerformanceReport struct {
	// Informações gerais
	StartTime       time.Time `json:"start_time"`
	ReportTime      time.Time `json:"report_time"`
	Duration        string    `json:"duration"`
	
	// Contadores
	TotalEvents     int64 `json:"total_events"`
	ProcessedEvents int64 `json:"processed_events"`
	ErrorCount      int64 `json:"error_count"`
	SuccessRate     float64 `json:"success_rate"`
	
	// Throughput
	EventsPerSecond  float64 `json:"events_per_second"`
	BatchesPerSecond float64 `json:"batches_per_second"`
	
	// Latência
	AvgProcessingTimeMs float64 `json:"avg_processing_time_ms"`
	MinProcessingTimeMs float64 `json:"min_processing_time_ms"`
	MaxProcessingTimeMs float64 `json:"max_processing_time_ms"`
	
	// Métricas por componente
	Components map[string]*ComponentMetrics `json:"components"`
	
	// Recursos
	ResourceStats ResourceStats `json:"resource_stats"`
	
	// Pool stats
	PoolStats PoolStats `json:"pool_stats"`
	
	// Histórico de throughput
	ThroughputHistory []ThroughputSnapshot `json:"throughput_history"`
}

// NewMetricsCollector cria um novo coletor de métricas
func NewMetricsCollector(reportInterval time.Duration, logger *logrus.Logger) *MetricsCollector {
	return &MetricsCollector{
		logger:            logger,
		startTime:         time.Now(),
		componentMetrics:  make(map[string]*ComponentMetrics),
		throughputHistory: make([]ThroughputSnapshot, 0),
		maxHistorySize:    120, // 10 minutos de histórico (5s * 120)
		reportInterval:    reportInterval,
		stopReporting:     make(chan struct{}),
		minProcessingTime: float64(^uint64(0) >> 1), // Max float64
	}
}

// Start inicia coleta automática de métricas
func (mc *MetricsCollector) Start() {
	mc.logger.Info("Iniciando coletor de métricas")
	go mc.reportingLoop()
}

// Stop para a coleta de métricas
func (mc *MetricsCollector) Stop() {
	mc.logger.Info("Parando coletor de métricas")
	close(mc.stopReporting)
}

// RecordEvent registra processamento de um evento
func (mc *MetricsCollector) RecordEvent(success bool, processingTime time.Duration) {
	atomic.AddInt64(&mc.totalEvents, 1)
	
	if success {
		atomic.AddInt64(&mc.processedEvents, 1)
	} else {
		atomic.AddInt64(&mc.errorCount, 1)
	}
	
	// Atualiza métricas de latência
	mc.updateLatencyMetrics(processingTime)
}

// RecordBatch registra processamento de um batch
func (mc *MetricsCollector) RecordBatch(success bool, batchSize int, processingTime time.Duration) {
	atomic.AddInt64(&mc.totalBatches, 1)
	
	if success {
		atomic.AddInt64(&mc.processedBatches, 1)
		atomic.AddInt64(&mc.processedEvents, int64(batchSize))
	} else {
		atomic.AddInt64(&mc.errorCount, int64(batchSize))
	}
	
	mc.updateLatencyMetrics(processingTime)
}

// RecordComponentMetric registra métrica de um componente específico
func (mc *MetricsCollector) RecordComponentMetric(componentName string, success bool, processingTime time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	component, exists := mc.componentMetrics[componentName]
	if !exists {
		component = &ComponentMetrics{
			Name:    componentName,
			MinTime: int64(^uint64(0) >> 1), // Max int64
		}
		mc.componentMetrics[componentName] = component
	}
	
	component.ProcessedItems++
	component.LastUpdate = time.Now()
	
	if !success {
		component.ErrorCount++
		return
	}
	
	timeMs := processingTime.Nanoseconds() / 1000000
	component.TotalTime += timeMs
	
	if timeMs < component.MinTime {
		component.MinTime = timeMs
	}
	if timeMs > component.MaxTime {
		component.MaxTime = timeMs
	}
	
	// Calcula tempo médio
	if component.ProcessedItems > 0 {
		component.AvgTime = float64(component.TotalTime) / float64(component.ProcessedItems)
	}
	
	// Calcula throughput
	duration := time.Since(mc.startTime).Seconds()
	if duration > 0 {
		component.Throughput = float64(component.ProcessedItems) / duration
	}
}

// updateLatencyMetrics atualiza métricas de latência
func (mc *MetricsCollector) updateLatencyMetrics(processingTime time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	timeMs := float64(processingTime.Nanoseconds()) / 1000000.0
	
	if timeMs < mc.minProcessingTime {
		mc.minProcessingTime = timeMs
	}
	if timeMs > mc.maxProcessingTime {
		mc.maxProcessingTime = timeMs
	}
	
	// Calcula tempo médio (aproximação simples)
	totalEvents := atomic.LoadInt64(&mc.totalEvents)
	if totalEvents > 0 {
		mc.avgProcessingTime = (mc.avgProcessingTime*float64(totalEvents-1) + timeMs) / float64(totalEvents)
	}
}

// calculateThroughput calcula throughput atual
func (mc *MetricsCollector) calculateThroughput() {
	duration := time.Since(mc.startTime).Seconds()
	if duration > 0 {
		mc.eventsPerSecond = float64(atomic.LoadInt64(&mc.processedEvents)) / duration
		mc.batchesPerSecond = float64(atomic.LoadInt64(&mc.processedBatches)) / duration
	}
}

// addThroughputSnapshot adiciona snapshot de throughput ao histórico
func (mc *MetricsCollector) addThroughputSnapshot(resourceStats ResourceStats) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	snapshot := ThroughputSnapshot{
		Timestamp:        time.Now(),
		EventsPerSecond:  mc.eventsPerSecond,
		BatchesPerSecond: mc.batchesPerSecond,
		ActiveWorkers:    resourceStats.NumGoroutines,
		MemoryUsageMB:    resourceStats.MemoryUsageMB,
	}
	
	mc.throughputHistory = append(mc.throughputHistory, snapshot)
	
	// Mantém tamanho do histórico
	if len(mc.throughputHistory) > mc.maxHistorySize {
		mc.throughputHistory = mc.throughputHistory[1:]
	}
}

// GetReport gera relatório completo de performance
func (mc *MetricsCollector) GetReport(resourceStats ResourceStats, poolStats PoolStats) PerformanceReport {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	
	mc.calculateThroughput()
	
	totalEvents := atomic.LoadInt64(&mc.totalEvents)
	processedEvents := atomic.LoadInt64(&mc.processedEvents)
	errorCount := atomic.LoadInt64(&mc.errorCount)
	
	successRate := 0.0
	if totalEvents > 0 {
		successRate = float64(processedEvents) / float64(totalEvents) * 100.0
	}
	
	// Copia métricas de componentes
	components := make(map[string]*ComponentMetrics)
	for name, metrics := range mc.componentMetrics {
		componentCopy := *metrics
		components[name] = &componentCopy
	}
	
	// Copia histórico
	history := make([]ThroughputSnapshot, len(mc.throughputHistory))
	copy(history, mc.throughputHistory)
	
	return PerformanceReport{
		StartTime:           mc.startTime,
		ReportTime:          time.Now(),
		Duration:            time.Since(mc.startTime).String(),
		TotalEvents:         totalEvents,
		ProcessedEvents:     processedEvents,
		ErrorCount:          errorCount,
		SuccessRate:         successRate,
		EventsPerSecond:     mc.eventsPerSecond,
		BatchesPerSecond:    mc.batchesPerSecond,
		AvgProcessingTimeMs: mc.avgProcessingTime,
		MinProcessingTimeMs: mc.minProcessingTime,
		MaxProcessingTimeMs: mc.maxProcessingTime,
		Components:          components,
		ResourceStats:       resourceStats,
		PoolStats:           poolStats,
		ThroughputHistory:   history,
	}
}

// reportingLoop loop de relatórios automáticos
func (mc *MetricsCollector) reportingLoop() {
	ticker := time.NewTicker(mc.reportInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			mc.calculateThroughput()
			
			mc.logger.WithFields(logrus.Fields{
				"events_per_second":  mc.eventsPerSecond,
				"batches_per_second": mc.batchesPerSecond,
				"total_events":       atomic.LoadInt64(&mc.totalEvents),
				"processed_events":   atomic.LoadInt64(&mc.processedEvents),
				"error_count":        atomic.LoadInt64(&mc.errorCount),
			}).Info("Métricas de performance")
			
		case <-mc.stopReporting:
			return
		}
	}
}

// LogReport loga relatório completo
func (mc *MetricsCollector) LogReport(resourceStats ResourceStats, poolStats PoolStats) {
	report := mc.GetReport(resourceStats, poolStats)
	
	reportJSON, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		mc.logger.Errorf("Erro ao serializar relatório: %v", err)
		return
	}
	
	mc.logger.WithField("performance_report", string(reportJSON)).Info("Relatório de performance")
}
