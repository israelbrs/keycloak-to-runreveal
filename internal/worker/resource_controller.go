package worker

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// ResourceController gerencia recursos do sistema e ajusta paralelismo dinamicamente
type ResourceController struct {
	// Configurações
	maxMemoryMB     int
	maxCPUPercent   float64
	checkInterval   time.Duration
	logger          *logrus.Logger
	
	// Controle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	
	// Estado atual
	mu                sync.RWMutex
	currentStats      ResourceStats
	scalingActions    []ScalingAction
	isOverLimit       bool
	lastScalingTime   time.Time
	scalingCooldown   time.Duration
	
	// Callbacks para ajuste de recursos
	callbacks []ResourceCallback
	
	// Configurações adaptativas
	adaptiveScaling   bool
	baseWorkerCounts  WorkerCounts
	currentWorkerCounts WorkerCounts
	
	// Histórico para decisões inteligentes
	statsHistory      []ResourceStats
	maxHistorySize    int
}

// ResourceCallback define callback para ajuste de recursos
type ResourceCallback func(action ScalingAction, stats ResourceStats)

// ScalingAction representa uma ação de escalonamento
type ScalingAction struct {
	Type        string    `json:"type"`        // "scale_up", "scale_down", "maintain"
	Component   string    `json:"component"`   // "fetch_workers", "process_workers", etc.
	OldValue    int       `json:"old_value"`
	NewValue    int       `json:"new_value"`
	Reason      string    `json:"reason"`
	Timestamp   time.Time `json:"timestamp"`
}

// WorkerCounts representa contadores de workers
type WorkerCounts struct {
	FetchWorkers     int `json:"fetch_workers"`
	ProcessWorkers   int `json:"process_workers"`
	SerializeWorkers int `json:"serialize_workers"`
	WriteWorkers     int `json:"write_workers"`
	MaxConcurrentDays int `json:"max_concurrent_days"`
}

// ResourceControllerConfig configurações do controlador de recursos
type ResourceControllerConfig struct {
	MaxMemoryMB       int           `json:"max_memory_mb"`
	MaxCPUPercent     float64       `json:"max_cpu_percent"`
	CheckInterval     time.Duration `json:"check_interval"`
	AdaptiveScaling   bool          `json:"adaptive_scaling"`
	ScalingCooldown   time.Duration `json:"scaling_cooldown"`
	BaseWorkerCounts  WorkerCounts  `json:"base_worker_counts"`
}

// NewResourceController cria um novo controlador de recursos
func NewResourceController(config ResourceControllerConfig, logger *logrus.Logger) *ResourceController {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &ResourceController{
		maxMemoryMB:         config.MaxMemoryMB,
		maxCPUPercent:       config.MaxCPUPercent,
		checkInterval:       config.CheckInterval,
		logger:              logger,
		ctx:                 ctx,
		cancel:              cancel,
		adaptiveScaling:     config.AdaptiveScaling,
		scalingCooldown:     config.ScalingCooldown,
		baseWorkerCounts:    config.BaseWorkerCounts,
		currentWorkerCounts: config.BaseWorkerCounts,
		maxHistorySize:      60, // 5 minutos de histórico (5s * 60)
		statsHistory:        make([]ResourceStats, 0, 60),
	}
}

// Start inicia o monitoramento de recursos
func (rc *ResourceController) Start() {
	rc.logger.Info("Iniciando controlador de recursos")
	
	rc.wg.Add(1)
	go rc.monitorLoop()
}

// Stop para o monitoramento de recursos
func (rc *ResourceController) Stop() {
	rc.logger.Info("Parando controlador de recursos")
	rc.cancel()
	rc.wg.Wait()
}

// AddCallback adiciona callback para notificações de escalonamento
func (rc *ResourceController) AddCallback(callback ResourceCallback) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.callbacks = append(rc.callbacks, callback)
}

// GetCurrentStats retorna estatísticas atuais
func (rc *ResourceController) GetCurrentStats() ResourceStats {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.currentStats
}

// GetCurrentWorkerCounts retorna contadores atuais de workers
func (rc *ResourceController) GetCurrentWorkerCounts() WorkerCounts {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.currentWorkerCounts
}

// GetScalingHistory retorna histórico de ações de escalonamento
func (rc *ResourceController) GetScalingHistory() []ScalingAction {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	
	// Retorna cópia do slice
	history := make([]ScalingAction, len(rc.scalingActions))
	copy(history, rc.scalingActions)
	return history
}

// monitorLoop executa o loop principal de monitoramento
func (rc *ResourceController) monitorLoop() {
	defer rc.wg.Done()
	
	ticker := time.NewTicker(rc.checkInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			rc.checkAndAdjustResources()
			
		case <-rc.ctx.Done():
			return
		}
	}
}

// checkAndAdjustResources verifica recursos e ajusta se necessário
func (rc *ResourceController) checkAndAdjustResources() {
	// Coleta estatísticas atuais
	stats := rc.collectResourceStats()
	
	rc.mu.Lock()
	rc.currentStats = stats
	rc.addToHistory(stats)
	rc.mu.Unlock()
	
	// Verifica se está acima dos limites
	wasOverLimit := rc.isOverLimit
	rc.isOverLimit = stats.MemoryUsageMB > float64(rc.maxMemoryMB) || 
					 stats.CPUUsagePercent > rc.maxCPUPercent
	
	// Log de recursos em debug
	if rc.logger.Level == logrus.DebugLevel {
		rc.logger.WithFields(logrus.Fields{
			"memory_mb":    stats.MemoryUsageMB,
			"cpu_percent":  stats.CPUUsagePercent,
			"goroutines":   stats.NumGoroutines,
			"over_limit":   rc.isOverLimit,
		}).Debug("Estatísticas de recursos")
	}
	
	// Aplica escalonamento adaptativo se habilitado
	if rc.adaptiveScaling {
		rc.performAdaptiveScaling(stats, wasOverLimit)
	}
	
	// Alerta se recursos críticos
	if rc.isOverLimit && !wasOverLimit {
		rc.logger.WithFields(logrus.Fields{
			"memory_mb":   stats.MemoryUsageMB,
			"memory_limit": rc.maxMemoryMB,
			"cpu_percent": stats.CPUUsagePercent,
			"cpu_limit":   rc.maxCPUPercent,
		}).Warn("Recursos acima do limite - considerando redução de paralelismo")
	}
}

// collectResourceStats coleta estatísticas de recursos
func (rc *ResourceController) collectResourceStats() ResourceStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	memoryUsageMB := float64(m.Alloc) / 1024 / 1024
	numGoroutines := runtime.NumGoroutine()
	
	// Estimativa simples de CPU baseada em goroutines ativas
	// Em produção, usar bibliotecas específicas como gopsutil
	cpuUsagePercent := rc.estimateCPUUsage(numGoroutines)
	
	return ResourceStats{
		MemoryUsageMB:   memoryUsageMB,
		CPUUsagePercent: cpuUsagePercent,
		NumGoroutines:   numGoroutines,
		IsOverLimit:     memoryUsageMB > float64(rc.maxMemoryMB) || cpuUsagePercent > rc.maxCPUPercent,
	}
}

// estimateCPUUsage estima uso de CPU baseado em goroutines
func (rc *ResourceController) estimateCPUUsage(goroutines int) float64 {
	// Estimativa simples: cada 10 goroutines ativas = ~10% CPU
	// Em produção, usar medição real de CPU
	baseGoroutines := 20 // Goroutines base do sistema
	activeGoroutines := goroutines - baseGoroutines
	if activeGoroutines < 0 {
		activeGoroutines = 0
	}
	
	cpuPercent := float64(activeGoroutines) / 10.0 * 10.0
	if cpuPercent > 100.0 {
		cpuPercent = 100.0
	}
	
	return cpuPercent
}

// performAdaptiveScaling executa escalonamento adaptativo
func (rc *ResourceController) performAdaptiveScaling(stats ResourceStats, wasOverLimit bool) {
	now := time.Now()
	
	// Verifica cooldown
	if now.Sub(rc.lastScalingTime) < rc.scalingCooldown {
		return
	}
	
	// Analisa tendência baseada no histórico
	trend := rc.analyzeTrend()
	
	var actions []ScalingAction
	
	if stats.IsOverLimit {
		// Recursos acima do limite - reduz paralelismo
		actions = rc.generateScaleDownActions(stats, trend)
	} else if !wasOverLimit && rc.hasCapacityForScaleUp(stats, trend) {
		// Recursos OK e tendência estável - pode aumentar paralelismo
		actions = rc.generateScaleUpActions(stats, trend)
	}
	
	// Aplica ações
	for _, action := range actions {
		rc.applyScalingAction(action)
	}
	
	if len(actions) > 0 {
		rc.lastScalingTime = now
	}
}

// analyzeTrend analisa tendência de uso de recursos
func (rc *ResourceController) analyzeTrend() string {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	
	if len(rc.statsHistory) < 3 {
		return "insufficient_data"
	}
	
	recent := rc.statsHistory[len(rc.statsHistory)-3:]
	
	// Analisa tendência de memória
	memoryTrend := "stable"
	if recent[2].MemoryUsageMB > recent[1].MemoryUsageMB && recent[1].MemoryUsageMB > recent[0].MemoryUsageMB {
		memoryTrend = "increasing"
	} else if recent[2].MemoryUsageMB < recent[1].MemoryUsageMB && recent[1].MemoryUsageMB < recent[0].MemoryUsageMB {
		memoryTrend = "decreasing"
	}
	
	return memoryTrend
}

// hasCapacityForScaleUp verifica se há capacidade para aumentar paralelismo
func (rc *ResourceController) hasCapacityForScaleUp(stats ResourceStats, trend string) bool {
	memoryBuffer := float64(rc.maxMemoryMB) * 0.7 // 70% do limite
	cpuBuffer := rc.maxCPUPercent * 0.7           // 70% do limite
	
	return stats.MemoryUsageMB < memoryBuffer && 
		   stats.CPUUsagePercent < cpuBuffer && 
		   trend != "increasing"
}

// generateScaleDownActions gera ações para reduzir paralelismo
func (rc *ResourceController) generateScaleDownActions(stats ResourceStats, trend string) []ScalingAction {
	var actions []ScalingAction
	now := time.Now()
	
	rc.mu.Lock()
	defer rc.mu.Unlock()
	
	// Reduz workers de processamento primeiro (mais intensivos)
	if rc.currentWorkerCounts.ProcessWorkers > 1 {
		newCount := rc.currentWorkerCounts.ProcessWorkers - 1
		actions = append(actions, ScalingAction{
			Type:      "scale_down",
			Component: "process_workers",
			OldValue:  rc.currentWorkerCounts.ProcessWorkers,
			NewValue:  newCount,
			Reason:    "high_resource_usage",
			Timestamp: now,
		})
		rc.currentWorkerCounts.ProcessWorkers = newCount
	}
	
	// Reduz dias concorrentes se necessário
	if len(actions) == 0 && rc.currentWorkerCounts.MaxConcurrentDays > 1 {
		newCount := rc.currentWorkerCounts.MaxConcurrentDays - 1
		actions = append(actions, ScalingAction{
			Type:      "scale_down",
			Component: "max_concurrent_days",
			OldValue:  rc.currentWorkerCounts.MaxConcurrentDays,
			NewValue:  newCount,
			Reason:    "high_resource_usage",
			Timestamp: now,
		})
		rc.currentWorkerCounts.MaxConcurrentDays = newCount
	}
	
	return actions
}

// generateScaleUpActions gera ações para aumentar paralelismo
func (rc *ResourceController) generateScaleUpActions(stats ResourceStats, trend string) []ScalingAction {
	var actions []ScalingAction
	now := time.Now()
	
	rc.mu.Lock()
	defer rc.mu.Unlock()
	
	// Aumenta workers de processamento se abaixo do máximo
	maxProcessWorkers := rc.baseWorkerCounts.ProcessWorkers * 2 // Máximo 2x o valor base
	if rc.currentWorkerCounts.ProcessWorkers < maxProcessWorkers {
		newCount := rc.currentWorkerCounts.ProcessWorkers + 1
		actions = append(actions, ScalingAction{
			Type:      "scale_up",
			Component: "process_workers",
			OldValue:  rc.currentWorkerCounts.ProcessWorkers,
			NewValue:  newCount,
			Reason:    "low_resource_usage",
			Timestamp: now,
		})
		rc.currentWorkerCounts.ProcessWorkers = newCount
	}
	
	return actions
}

// applyScalingAction aplica uma ação de escalonamento
func (rc *ResourceController) applyScalingAction(action ScalingAction) {
	rc.mu.Lock()
	rc.scalingActions = append(rc.scalingActions, action)
	rc.mu.Unlock()
	
	rc.logger.WithFields(logrus.Fields{
		"type":      action.Type,
		"component": action.Component,
		"old_value": action.OldValue,
		"new_value": action.NewValue,
		"reason":    action.Reason,
	}).Info("Aplicando ação de escalonamento")
	
	// Notifica callbacks
	rc.mu.RLock()
	callbacks := rc.callbacks
	rc.mu.RUnlock()
	
	for _, callback := range callbacks {
		go callback(action, rc.currentStats)
	}
}

// addToHistory adiciona estatística ao histórico
func (rc *ResourceController) addToHistory(stats ResourceStats) {
	if len(rc.statsHistory) >= rc.maxHistorySize {
		// Remove o mais antigo
		rc.statsHistory = rc.statsHistory[1:]
	}
	rc.statsHistory = append(rc.statsHistory, stats)
}
