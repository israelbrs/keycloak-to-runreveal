package metrics

import (
	"time"

	"github.com/sirupsen/logrus"
)

// Metrics representa as métricas da aplicação
type Metrics struct {
	logger *logrus.Logger
	
	// Contadores
	EventsProcessed   int64
	EventsErrors      int64
	FilesGenerated    int64
	DatabaseQueries   int64
	
	// Tempos
	LastProcessTime   time.Time
	ProcessingTime    time.Duration
	DatabaseLatency   time.Duration
	
	// Status
	IsProcessing      bool
	LastError         string
	LastErrorTime     time.Time
}

// New cria uma nova instância de métricas
func New(logger *logrus.Logger) *Metrics {
	return &Metrics{
		logger: logger,
	}
}

// IncrementEventsProcessed incrementa o contador de eventos processados
func (m *Metrics) IncrementEventsProcessed(count int64) {
	m.EventsProcessed += count
	m.logger.Debugf("Eventos processados: +%d (total: %d)", count, m.EventsProcessed)
}

// IncrementEventsErrors incrementa o contador de erros
func (m *Metrics) IncrementEventsErrors() {
	m.EventsErrors++
	m.logger.Debugf("Erros de eventos: %d", m.EventsErrors)
}

// IncrementFilesGenerated incrementa o contador de arquivos gerados
func (m *Metrics) IncrementFilesGenerated() {
	m.FilesGenerated++
	m.logger.Debugf("Arquivos gerados: %d", m.FilesGenerated)
}

// IncrementDatabaseQueries incrementa o contador de queries do banco
func (m *Metrics) IncrementDatabaseQueries() {
	m.DatabaseQueries++
}

// SetProcessingStatus define o status de processamento
func (m *Metrics) SetProcessingStatus(isProcessing bool) {
	m.IsProcessing = isProcessing
	if isProcessing {
		m.LastProcessTime = time.Now()
	}
}

// SetProcessingTime define o tempo de processamento
func (m *Metrics) SetProcessingTime(duration time.Duration) {
	m.ProcessingTime = duration
	m.logger.Debugf("Tempo de processamento: %v", duration)
}

// SetDatabaseLatency define a latência do banco de dados
func (m *Metrics) SetDatabaseLatency(duration time.Duration) {
	m.DatabaseLatency = duration
}

// SetLastError define o último erro
func (m *Metrics) SetLastError(err string) {
	m.LastError = err
	m.LastErrorTime = time.Now()
	m.logger.Errorf("Último erro: %s", err)
}

// GetSummary retorna um resumo das métricas
func (m *Metrics) GetSummary() map[string]interface{} {
	return map[string]interface{}{
		"events_processed":    m.EventsProcessed,
		"events_errors":       m.EventsErrors,
		"files_generated":     m.FilesGenerated,
		"database_queries":    m.DatabaseQueries,
		"last_process_time":   m.LastProcessTime,
		"processing_time_ms":  m.ProcessingTime.Milliseconds(),
		"database_latency_ms": m.DatabaseLatency.Milliseconds(),
		"is_processing":       m.IsProcessing,
		"last_error":          m.LastError,
		"last_error_time":     m.LastErrorTime,
		"uptime_seconds":      time.Since(m.LastProcessTime).Seconds(),
	}
}

// LogSummary registra um resumo das métricas
func (m *Metrics) LogSummary() {
	m.logger.WithFields(logrus.Fields{
		"events_processed":    m.EventsProcessed,
		"events_errors":       m.EventsErrors,
		"files_generated":     m.FilesGenerated,
		"database_queries":    m.DatabaseQueries,
		"processing_time_ms":  m.ProcessingTime.Milliseconds(),
		"database_latency_ms": m.DatabaseLatency.Milliseconds(),
		"is_processing":       m.IsProcessing,
	}).Info("Resumo das métricas")
}
