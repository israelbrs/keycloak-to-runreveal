package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

// Config contém todas as configurações da aplicação
type Config struct {
	Database DatabaseConfig `json:"database"`
	Worker   WorkerConfig   `json:"worker"`
	Logging  LoggingConfig  `json:"logging"`
}

// DatabaseConfig contém as configurações do banco de dados
type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
	SSLMode  string `json:"ssl_mode"`
}

// RunRevealConfig contém as configurações do RunReveal
type RunRevealConfig struct {
	WorkspaceID string `json:"workspace_id"`
	SourceID    string `json:"source_id"`
	SourceType  string `json:"source_type"`
	SourceTTL   uint32 `json:"source_ttl"`
}

// WorkerConfig contém as configurações do worker
type WorkerConfig struct {
	OutputDir            string         `json:"output_dir"`
	BatchSize            int            `json:"batch_size"`
	WorkerInterval       time.Duration  `json:"-"`               // Não serializar duration diretamente
	WorkerIntervalString string         `json:"worker_interval"` // String para serialização
	Timezone             *time.Location `json:"-"`               // Não serializar timezone diretamente
	TimezoneString       string         `json:"timezone"`        // String para serialização
	TodayOnlyMode        bool           `json:"today_only_mode"`
	MemoryMonitoring     bool           `json:"memory_monitoring"`

	// Configurações de Processamento Incremental
	IncrementalMode      bool           `json:"incremental_mode"`      // Habilita processamento incremental
	CheckpointFile       string         `json:"checkpoint_file"`       // Arquivo para salvar checkpoint
	MaxLookbackHours     int            `json:"max_lookback_hours"`    // Máximo de horas para olhar para trás
	IncrementalInterval  time.Duration  `json:"-"`                     // Intervalo para modo incremental
	IncrementalIntervalString string    `json:"incremental_interval"`  // String para serialização

	// Configurações de Paralelismo
	Parallelism ParallelismConfig `json:"parallelism"`
}

// ParallelismConfig contém as configurações de paralelismo
type ParallelismConfig struct {
	// Paralelismo de Dias
	MaxConcurrentDays    int  `json:"max_concurrent_days"`    // Máximo de dias processados simultaneamente
	EnableDayParallelism bool `json:"enable_day_parallelism"` // Habilita processamento paralelo de dias

	// Pipeline Configuration
	EnablePipeline       bool `json:"enable_pipeline"`        // Habilita pipeline de processamento
	PipelineBufferSize   int  `json:"pipeline_buffer_size"`   // Tamanho dos buffers entre stages

	// Worker Pools por Stage
	FetchWorkers     int `json:"fetch_workers"`     // Workers para busca de dados
	ProcessWorkers   int `json:"process_workers"`   // Workers para conversão de eventos
	SerializeWorkers int `json:"serialize_workers"` // Workers para serialização JSON
	WriteWorkers     int `json:"write_workers"`     // Workers para escrita de arquivos

	// Controle de Recursos
	EnableResourceControl bool    `json:"enable_resource_control"` // Habilita controle automático de recursos
	MaxMemoryUsageMB     int     `json:"max_memory_usage_mb"`     // Limite de memória em MB
	MaxCPUUsagePercent   float64 `json:"max_cpu_usage_percent"`   // Limite de CPU em %

	// Configurações Avançadas
	AdaptiveScaling      bool `json:"adaptive_scaling"`       // Habilita escalonamento adaptativo
	ResourceCheckInterval time.Duration `json:"-"`           // Intervalo de verificação de recursos
	ResourceCheckIntervalString string `json:"resource_check_interval"` // String para serialização

	// Configurações específicas para TODAY_ONLY_MODE
	TodayOnlyOptimizations TodayOnlyConfig `json:"today_only_optimizations"`
}

// TodayOnlyConfig configurações específicas para modo today_only
type TodayOnlyConfig struct {
	EnableParallelism    bool `json:"enable_parallelism"`     // Habilita paralelismo para today_only_mode
	AutoSelectStrategy   bool `json:"auto_select_strategy"`   // Seleciona estratégia automaticamente baseada no volume
	MinEventsForPipeline int  `json:"min_events_for_pipeline"` // Mínimo de eventos para usar pipeline
	MinEventsForWorkers  int  `json:"min_events_for_workers"`  // Mínimo de eventos para usar worker pools
	MaxBatchSize         int  `json:"max_batch_size"`          // Tamanho máximo de batch para today_only
	OptimizedWorkers     int  `json:"optimized_workers"`       // Número de workers otimizado para today_only
}

// LoggingConfig contém as configurações de logging
type LoggingConfig struct {
	Level       logrus.Level `json:"-"`     // Não serializar Level diretamente
	LevelString string       `json:"level"` // String para serialização
}

// LoadFromJSON carrega as configurações de um arquivo JSON
func LoadFromJSON(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo de configuração %s: %w", filename, err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("erro ao fazer parse do JSON: %w", err)
	}

	// Converte string para duração
	if config.Worker.WorkerIntervalString != "" {
		duration, err := time.ParseDuration(config.Worker.WorkerIntervalString)
		if err != nil {
			logrus.Warnf("Erro ao fazer parse da duração %s: %v, usando 1h", config.Worker.WorkerIntervalString, err)
			duration = time.Hour
		}
		config.Worker.WorkerInterval = duration
	} else {
		config.Worker.WorkerInterval = time.Hour
	}

	// Converte string para timezone
	if config.Worker.TimezoneString != "" {
		timezone, err := time.LoadLocation(config.Worker.TimezoneString)
		if err != nil {
			logrus.Warnf("Erro ao carregar timezone %s: %v, usando UTC", config.Worker.TimezoneString, err)
			timezone = time.UTC
		}
		config.Worker.Timezone = timezone
	} else {
		config.Worker.Timezone = time.UTC
	}

	// Converte string para log level
	if config.Logging.LevelString != "" {
		level, err := logrus.ParseLevel(config.Logging.LevelString)
		if err != nil {
			logrus.Warnf("Erro ao fazer parse do log level %s: %v, usando info", config.Logging.LevelString, err)
			level = logrus.InfoLevel
		}
		config.Logging.Level = level
	} else {
		config.Logging.Level = logrus.InfoLevel
	}

	// Parse resource check interval
	if config.Worker.Parallelism.ResourceCheckIntervalString != "" {
		interval, err := time.ParseDuration(config.Worker.Parallelism.ResourceCheckIntervalString)
		if err != nil {
			logrus.Warnf("Erro ao fazer parse do resource_check_interval %s: %v, usando 5s", config.Worker.Parallelism.ResourceCheckIntervalString, err)
			interval = 5 * time.Second
		}
		config.Worker.Parallelism.ResourceCheckInterval = interval
	} else {
		config.Worker.Parallelism.ResourceCheckInterval = 5 * time.Second
	}

	// Aplica valores padrão para configurações de paralelismo
	config.applyParallelismDefaults()

	return &config, nil
}

// Load carrega as configurações do arquivo JSON
func Load() (*Config, error) {
	configFile := "config.json"

	// Verifica se o arquivo existe
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("arquivo de configuração %s não encontrado. Copie config.json.example para config.json e configure suas credenciais", configFile)
	}

	logrus.Info("Carregando configurações do arquivo config.json")
	return LoadFromJSON(configFile)
}

// GetDSN retorna a string de conexão do banco de dados
func (c *Config) GetDSN() string {
	return "host=" + c.Database.Host +
		" port=" + c.Database.Port +
		" user=" + c.Database.User +
		" password=" + c.Database.Password +
		" dbname=" + c.Database.Name +
		" sslmode=" + c.Database.SSLMode
}

// applyParallelismDefaults aplica valores padrão para configurações de paralelismo
func (c *Config) applyParallelismDefaults() {
	p := &c.Worker.Parallelism

	// Valores padrão baseados no número de CPUs disponíveis
	numCPU := 4 // Valor conservador, será ajustado dinamicamente

	// Paralelismo de Dias - padrão: desabilitado para compatibilidade
	if p.MaxConcurrentDays == 0 {
		p.MaxConcurrentDays = 2 // Máximo 2 dias simultâneos por padrão
	}

	// Pipeline - padrão: habilitado
	if p.PipelineBufferSize == 0 {
		p.PipelineBufferSize = 100 // Buffer de 100 itens entre stages
	}

	// Worker Pools - valores baseados no tipo de operação
	if p.FetchWorkers == 0 {
		p.FetchWorkers = 2 // I/O bound - poucos workers para não sobrecarregar DB
	}
	if p.ProcessWorkers == 0 {
		p.ProcessWorkers = numCPU // CPU bound - um worker por CPU
	}
	if p.SerializeWorkers == 0 {
		p.SerializeWorkers = numCPU / 2 // CPU bound mas menos intensivo
	}
	if p.WriteWorkers == 0 {
		p.WriteWorkers = 2 // I/O bound - poucos workers para escrita sequencial
	}

	// Controle de Recursos - padrão: habilitado com limites conservadores
	if p.MaxMemoryUsageMB == 0 {
		p.MaxMemoryUsageMB = 512 // 512MB por padrão
	}
	if p.MaxCPUUsagePercent == 0 {
		p.MaxCPUUsagePercent = 80.0 // 80% de CPU por padrão
	}

	// Configurações específicas para TODAY_ONLY_MODE
	todayOnly := &p.TodayOnlyOptimizations
	if todayOnly.MinEventsForPipeline == 0 {
		todayOnly.MinEventsForPipeline = 1000 // Pipeline para 1000+ eventos
	}
	if todayOnly.MinEventsForWorkers == 0 {
		todayOnly.MinEventsForWorkers = 100 // Worker pools para 100+ eventos
	}
	if todayOnly.MaxBatchSize == 0 {
		todayOnly.MaxBatchSize = 500 // Batch menor para today_only
	}
	if todayOnly.OptimizedWorkers == 0 {
		todayOnly.OptimizedWorkers = 2 // 2 workers por padrão para today_only
	}
	// EnableParallelism e AutoSelectStrategy ficam false por padrão para compatibilidade

	// Configurações incrementais
	worker := &c.Worker
	if worker.CheckpointFile == "" {
		worker.CheckpointFile = filepath.Join(worker.OutputDir, "checkpoint.json")
	}
	if worker.MaxLookbackHours == 0 {
		worker.MaxLookbackHours = 24 // Padrão: máximo 24 horas para trás
	}

	// Converte string para duração do intervalo incremental
	if worker.IncrementalIntervalString != "" {
		if interval, err := time.ParseDuration(worker.IncrementalIntervalString); err == nil {
			worker.IncrementalInterval = interval
		} else {
			logrus.Warnf("Erro ao fazer parse do incremental_interval %s: %v, usando padrão", worker.IncrementalIntervalString, err)
		}
	}

	// Se modo incremental está habilitado mas não tem intervalo específico, usa padrão
	if worker.IncrementalMode && worker.IncrementalInterval == 0 {
		worker.IncrementalInterval = 5 * time.Minute // Padrão: 5 minutos para modo incremental
		worker.IncrementalIntervalString = "5m"
	}
}
