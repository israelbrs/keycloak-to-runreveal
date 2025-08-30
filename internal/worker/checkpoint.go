package worker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// Checkpoint representa um ponto de controle do processamento
type Checkpoint struct {
	LastProcessedTime int64     `json:"last_processed_time"` // Timestamp em milissegundos
	LastRunTime       time.Time `json:"last_run_time"`       // Hora da última execução
	ProcessedEvents   int64     `json:"processed_events"`    // Total de eventos processados
	Date              string    `json:"date"`                // Data do processamento (YYYY-MM-DD)
	Version           string    `json:"version"`             // Versão do checkpoint
}

// CheckpointManager gerencia checkpoints de processamento
type CheckpointManager struct {
	filePath string
	mu       sync.RWMutex
	logger   *logrus.Logger
}

// NewCheckpointManager cria um novo gerenciador de checkpoint
func NewCheckpointManager(filePath string, logger *logrus.Logger) *CheckpointManager {
	// Garante que o diretório existe
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		logger.Warnf("Erro ao criar diretório de checkpoint %s: %v", dir, err)
	}

	return &CheckpointManager{
		filePath: filePath,
		logger:   logger,
	}
}

// LoadCheckpoint carrega o checkpoint do arquivo
func (cm *CheckpointManager) LoadCheckpoint() (*Checkpoint, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// Verifica se arquivo existe
	if _, err := os.Stat(cm.filePath); os.IsNotExist(err) {
		cm.logger.Info("Arquivo de checkpoint não existe - primeira execução")
		return nil, nil
	}

	// Lê arquivo
	data, err := os.ReadFile(cm.filePath)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler checkpoint: %w", err)
	}

	// Deserializa
	var checkpoint Checkpoint
	if err := json.Unmarshal(data, &checkpoint); err != nil {
		return nil, fmt.Errorf("erro ao deserializar checkpoint: %w", err)
	}

	cm.logger.WithFields(logrus.Fields{
		"last_processed_time": checkpoint.LastProcessedTime,
		"last_run_time":       checkpoint.LastRunTime,
		"processed_events":    checkpoint.ProcessedEvents,
		"date":                checkpoint.Date,
	}).Info("Checkpoint carregado")

	return &checkpoint, nil
}

// SaveCheckpoint salva o checkpoint no arquivo
func (cm *CheckpointManager) SaveCheckpoint(checkpoint *Checkpoint) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Atualiza versão e timestamp
	checkpoint.Version = "1.0"
	checkpoint.LastRunTime = time.Now()

	// Serializa
	data, err := json.MarshalIndent(checkpoint, "", "  ")
	if err != nil {
		return fmt.Errorf("erro ao serializar checkpoint: %w", err)
	}

	// Escreve arquivo temporário primeiro
	tempFile := cm.filePath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("erro ao escrever checkpoint temporário: %w", err)
	}

	// Move arquivo temporário para final (operação atômica)
	if err := os.Rename(tempFile, cm.filePath); err != nil {
		os.Remove(tempFile) // Limpa arquivo temporário em caso de erro
		return fmt.Errorf("erro ao mover checkpoint: %w", err)
	}

	cm.logger.WithFields(logrus.Fields{
		"last_processed_time": checkpoint.LastProcessedTime,
		"processed_events":    checkpoint.ProcessedEvents,
		"date":                checkpoint.Date,
		"file":                cm.filePath,
	}).Info("Checkpoint salvo")

	return nil
}

// GetIncrementalTimeRange calcula o intervalo de tempo para processamento incremental
func (cm *CheckpointManager) GetIncrementalTimeRange(timezone *time.Location, maxLookbackHours int) (int64, int64, bool, error) {
	checkpoint, err := cm.LoadCheckpoint()
	if err != nil {
		return 0, 0, false, fmt.Errorf("erro ao carregar checkpoint: %w", err)
	}

	now := time.Now().In(timezone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, timezone)
	todayStr := today.Format("2006-01-02")

	// Se não há checkpoint ou é um dia diferente, processa o dia inteiro
	if checkpoint == nil || checkpoint.Date != todayStr {
		startTime := today.Unix() * 1000
		endTime := now.Unix() * 1000
		
		cm.logger.WithFields(logrus.Fields{
			"reason":     "no_checkpoint_or_new_day",
			"date":       todayStr,
			"start_time": startTime,
			"end_time":   endTime,
		}).Info("Processamento completo do dia")
		
		return startTime, endTime, false, nil
	}

	// Processamento incremental - desde APÓS o último timestamp processado
	// Adiciona 1ms para evitar reprocessar o último evento
	startTime := checkpoint.LastProcessedTime + 1
	endTime := now.Unix() * 1000

	// Validação de segurança - não olha muito para trás
	maxLookback := time.Duration(maxLookbackHours) * time.Hour
	minStartTime := now.Add(-maxLookback).Unix() * 1000

	if startTime < minStartTime {
		cm.logger.WithFields(logrus.Fields{
			"original_start": startTime,
			"adjusted_start": minStartTime,
			"max_lookback_hours": maxLookbackHours,
		}).Warn("Checkpoint muito antigo - limitando lookback")
		startTime = minStartTime
	}

	// Se não há novos eventos para processar (com margem de 1 segundo)
	if startTime > endTime {
		cm.logger.WithFields(logrus.Fields{
			"start_time": startTime,
			"end_time": endTime,
			"last_checkpoint": checkpoint.LastProcessedTime,
		}).Debug("Nenhum novo evento para processar")
		return 0, 0, true, nil // true indica que não há trabalho
	}

	cm.logger.WithFields(logrus.Fields{
		"start_time":       startTime,
		"end_time":         endTime,
		"last_checkpoint":  checkpoint.LastProcessedTime,
		"incremental":      true,
	}).Info("Processamento incremental")

	return startTime, endTime, true, nil
}

// CreateCheckpoint cria um novo checkpoint
func (cm *CheckpointManager) CreateCheckpoint(date string, lastProcessedTime int64, processedEvents int64) *Checkpoint {
	return &Checkpoint{
		LastProcessedTime: lastProcessedTime,
		LastRunTime:       time.Now(),
		ProcessedEvents:   processedEvents,
		Date:              date,
		Version:           "1.0",
	}
}

// UpdateCheckpoint atualiza um checkpoint existente
func (cm *CheckpointManager) UpdateCheckpoint(checkpoint *Checkpoint, lastProcessedTime int64, additionalEvents int64) {
	if lastProcessedTime > checkpoint.LastProcessedTime {
		checkpoint.LastProcessedTime = lastProcessedTime
	}
	checkpoint.ProcessedEvents += additionalEvents
	checkpoint.LastRunTime = time.Now()
}

// GetCheckpointPath retorna o caminho do arquivo de checkpoint
func (cm *CheckpointManager) GetCheckpointPath() string {
	return cm.filePath
}

// DeleteCheckpoint remove o arquivo de checkpoint
func (cm *CheckpointManager) DeleteCheckpoint() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if err := os.Remove(cm.filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("erro ao deletar checkpoint: %w", err)
	}

	cm.logger.Info("Checkpoint deletado")
	return nil
}

// ValidateCheckpoint valida se um checkpoint é válido
func (cm *CheckpointManager) ValidateCheckpoint(checkpoint *Checkpoint) error {
	if checkpoint == nil {
		return fmt.Errorf("checkpoint é nil")
	}

	if checkpoint.LastProcessedTime <= 0 {
		return fmt.Errorf("timestamp inválido: %d", checkpoint.LastProcessedTime)
	}

	if checkpoint.Date == "" {
		return fmt.Errorf("data não especificada")
	}

	// Valida formato da data
	if _, err := time.Parse("2006-01-02", checkpoint.Date); err != nil {
		return fmt.Errorf("formato de data inválido: %s", checkpoint.Date)
	}

	return nil
}
