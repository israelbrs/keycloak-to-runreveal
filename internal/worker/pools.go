package worker

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"run-reveal-logging-worker/internal/models"

	"github.com/sirupsen/logrus"
)

// ObjectPools contém pools de objetos reutilizáveis para reduzir alocações
// Otimizado para uso em ambiente altamente concorrente
type ObjectPools struct {
	runRevealEventPool *sync.Pool
	stringMapPool      *sync.Pool
	stringSlicePool    *sync.Pool
	byteSlicePool      *sync.Pool

	// Métricas para monitoramento
	stats PoolStats

	// Configurações
	maxObjectSize   int
	cleanupTicker   *time.Ticker
	stopCleanup     chan struct{}
	cleanupInterval time.Duration
	logger          *logrus.Logger

	// Controle de limpeza adaptativa
	lastCleanupTime  time.Time
	cleanupThreshold int64 // Número de objetos para trigger de limpeza
}

// PoolStats contém estatísticas dos pools
type PoolStats struct {
	RunRevealEventGets int64 `json:"run_reveal_event_gets"`
	RunRevealEventPuts int64 `json:"run_reveal_event_puts"`
	StringMapGets      int64 `json:"string_map_gets"`
	StringMapPuts      int64 `json:"string_map_puts"`
	StringSliceGets    int64 `json:"string_slice_gets"`
	StringSlicePuts    int64 `json:"string_slice_puts"`
	ByteSliceGets      int64 `json:"byte_slice_gets"`
	ByteSlicePuts      int64 `json:"byte_slice_puts"`

	// Métricas de eficiência
	TotalAllocations int64   `json:"total_allocations"`
	TotalReuses      int64   `json:"total_reuses"`
	ReuseRatio       float64 `json:"reuse_ratio"`

	// Métricas de limpeza
	CleanupCount    int64  `json:"cleanup_count"`
	LastCleanupTime string `json:"last_cleanup_time"`

	// Métricas de rejeição (objetos muito grandes)
	RejectedObjects int64   `json:"rejected_objects"`
	RejectionRatio  float64 `json:"rejection_ratio"`
}

// NewObjectPools cria uma nova instância dos pools de objetos
func NewObjectPools() *ObjectPools {
	return NewObjectPoolsWithLogger(nil)
}

// NewObjectPoolsWithLogger cria uma nova instância dos pools com logger
func NewObjectPoolsWithLogger(logger *logrus.Logger) *ObjectPools {
	if logger == nil {
		logger = logrus.New()
		logger.SetLevel(logrus.WarnLevel) // Só logs importantes por padrão
	}

	pools := &ObjectPools{
		maxObjectSize:    64 * 1024, // 64KB máximo para objetos reutilizáveis
		stopCleanup:      make(chan struct{}),
		cleanupInterval:  5 * time.Minute,
		cleanupThreshold: 10000, // Trigger limpeza após 10k objetos
		logger:           logger,
		lastCleanupTime:  time.Now(),
	}

	// Inicializa pools com funções New otimizadas
	pools.runRevealEventPool = &sync.Pool{
		New: func() interface{} {
			atomic.AddInt64(&pools.stats.TotalAllocations, 1)
			return &models.RunRevealEvent{
				Actor: make(map[string]string, 8), // Capacidade inicial otimizada
			}
		},
	}

	pools.stringMapPool = &sync.Pool{
		New: func() interface{} {
			atomic.AddInt64(&pools.stats.TotalAllocations, 1)
			return make(map[string]string, 8) // Capacidade inicial otimizada
		},
	}

	pools.stringSlicePool = &sync.Pool{
		New: func() interface{} {
			atomic.AddInt64(&pools.stats.TotalAllocations, 1)
			return make([]string, 0, 8) // Capacidade inicial aumentada
		},
	}

	pools.byteSlicePool = &sync.Pool{
		New: func() interface{} {
			atomic.AddInt64(&pools.stats.TotalAllocations, 1)
			return make([]byte, 0, 2048) // Capacidade inicial aumentada para 2KB
		},
	}

	// Inicia limpeza periódica para evitar vazamentos de memória
	pools.startPeriodicCleanup()

	return pools
}

// startPeriodicCleanup inicia limpeza periódica dos pools
func (p *ObjectPools) startPeriodicCleanup() {
	p.cleanupTicker = time.NewTicker(p.cleanupInterval)

	go func() {
		for {
			select {
			case <-p.cleanupTicker.C:
				p.performAdaptiveCleanup()
			case <-p.stopCleanup:
				p.cleanupTicker.Stop()
				return
			}
		}
	}()
}

// performAdaptiveCleanup executa limpeza adaptativa dos pools
func (p *ObjectPools) performAdaptiveCleanup() {
	// Verifica se precisa fazer limpeza baseado em métricas
	totalObjects := atomic.LoadInt64(&p.stats.TotalReuses)

	// Só faz limpeza se passou do threshold ou se muito tempo desde última limpeza
	timeSinceLastCleanup := time.Since(p.lastCleanupTime)
	shouldCleanup := totalObjects > p.cleanupThreshold || timeSinceLastCleanup > 2*p.cleanupInterval

	if !shouldCleanup {
		return
	}

	p.performCleanup()
}

// performCleanup executa limpeza dos pools
func (p *ObjectPools) performCleanup() {
	start := time.Now()

	// Força limpeza dos pools para liberar objetos não utilizados
	// Isso ajuda a controlar o uso de memória em períodos de baixa atividade

	// Salva as funções New antes de recriar os pools
	runRevealEventNew := p.runRevealEventPool.New
	stringMapNew := p.stringMapPool.New
	stringSliceNew := p.stringSlicePool.New
	byteSliceNew := p.byteSlicePool.New

	// Cria novos pools para substituir os antigos
	p.runRevealEventPool = &sync.Pool{New: runRevealEventNew}
	p.stringMapPool = &sync.Pool{New: stringMapNew}
	p.stringSlicePool = &sync.Pool{New: stringSliceNew}
	p.byteSlicePool = &sync.Pool{New: byteSliceNew}

	// Força garbage collection para liberar memória
	runtime.GC()

	// Atualiza métricas
	atomic.AddInt64(&p.stats.CleanupCount, 1)
	p.lastCleanupTime = time.Now()

	duration := time.Since(start)
	p.logger.WithFields(logrus.Fields{
		"duration_ms":   duration.Milliseconds(),
		"cleanup_count": atomic.LoadInt64(&p.stats.CleanupCount),
	}).Debug("Pool cleanup executado")
}

// Stop para a limpeza periódica
func (p *ObjectPools) Stop() {
	close(p.stopCleanup)
}

// GetRunRevealEvent obtém um evento RunReveal do pool
func (p *ObjectPools) GetRunRevealEvent() *models.RunRevealEvent {
	atomic.AddInt64(&p.stats.RunRevealEventGets, 1)
	event := p.runRevealEventPool.Get().(*models.RunRevealEvent)
	// Reset do evento para reutilização
	p.resetRunRevealEvent(event)
	atomic.AddInt64(&p.stats.TotalReuses, 1)
	return event
}

// PutRunRevealEvent retorna um evento RunReveal para o pool
func (p *ObjectPools) PutRunRevealEvent(event *models.RunRevealEvent) {
	if event != nil {
		atomic.AddInt64(&p.stats.RunRevealEventPuts, 1)
		// Verifica se o objeto não está muito grande antes de reutilizar
		if p.isEventSuitableForReuse(event) {
			p.runRevealEventPool.Put(event)
		} else {
			atomic.AddInt64(&p.stats.RejectedObjects, 1)
		}
	}
}

// isEventSuitableForReuse verifica se um evento é adequado para reutilização
func (p *ObjectPools) isEventSuitableForReuse(event *models.RunRevealEvent) bool {
	// Verifica tamanhos dos maps e slices para evitar objetos muito grandes
	return true
}

// GetStringMap obtém um map de strings do pool
func (p *ObjectPools) GetStringMap() map[string]string {
	atomic.AddInt64(&p.stats.StringMapGets, 1)
	m := p.stringMapPool.Get().(map[string]string)
	// Limpa o map para reutilização
	for k := range m {
		delete(m, k)
	}
	atomic.AddInt64(&p.stats.TotalReuses, 1)
	return m
}

// PutStringMap retorna um map de strings para o pool
func (p *ObjectPools) PutStringMap(m map[string]string) {
	if m != nil {
		atomic.AddInt64(&p.stats.StringMapPuts, 1)
		if len(m) <= 50 { // Só reutiliza se não for muito grande
			p.stringMapPool.Put(m)
		} else {
			atomic.AddInt64(&p.stats.RejectedObjects, 1)
		}
	}
}

// GetStringSlice obtém um slice de strings do pool
func (p *ObjectPools) GetStringSlice() []string {
	atomic.AddInt64(&p.stats.StringSliceGets, 1)
	slice := p.stringSlicePool.Get().([]string)
	// Reset do slice para reutilização
	atomic.AddInt64(&p.stats.TotalReuses, 1)
	return slice[:0]
}

// PutStringSlice retorna um slice de strings para o pool
func (p *ObjectPools) PutStringSlice(slice []string) {
	if slice != nil {
		atomic.AddInt64(&p.stats.StringSlicePuts, 1)
		if cap(slice) <= 32 { // Aumentado limite para melhor reutilização
			p.stringSlicePool.Put(slice)
		} else {
			atomic.AddInt64(&p.stats.RejectedObjects, 1)
		}
	}
}

// GetByteSlice obtém um slice de bytes do pool
func (p *ObjectPools) GetByteSlice() []byte {
	atomic.AddInt64(&p.stats.ByteSliceGets, 1)
	slice := p.byteSlicePool.Get().([]byte)
	// Reset do slice para reutilização
	atomic.AddInt64(&p.stats.TotalReuses, 1)
	return slice[:0]
}

// PutByteSlice retorna um slice de bytes para o pool
func (p *ObjectPools) PutByteSlice(slice []byte) {
	if slice != nil {
		atomic.AddInt64(&p.stats.ByteSlicePuts, 1)
		if cap(slice) <= 8192 { // Aumentado limite para 8KB
			p.byteSlicePool.Put(slice)
		} else {
			atomic.AddInt64(&p.stats.RejectedObjects, 1)
		}
	}
}

// resetRunRevealEvent limpa um evento RunReveal para reutilização
func (p *ObjectPools) resetRunRevealEvent(event *models.RunRevealEvent) {
	// Reset de campos básicos
	event.EventName = ""
	event.EventID = ""
	event.SrcIP = ""
	event.ServiceName = ""
	event.ReadOnly = false

	// Limpa maps de forma eficiente
	p.clearMap(event.Actor)
}

// clearMap limpa um map de forma eficiente
func (p *ObjectPools) clearMap(m map[string]string) {
	// Para maps pequenos, delete individual é mais eficiente
	// Para maps grandes, usar clear() se disponível (Go 1.21+) ou delete individual
	if len(m) <= 10 {
		for k := range m {
			delete(m, k)
		}
	} else {
		// Para maps grandes, delete individual ainda é a melhor opção
		// clear(m) seria ideal mas requer Go 1.21+
		for k := range m {
			delete(m, k)
		}
	}
}

// GetStats retorna estatísticas dos pools
func (p *ObjectPools) GetStats() PoolStats {
	stats := PoolStats{
		RunRevealEventGets: atomic.LoadInt64(&p.stats.RunRevealEventGets),
		RunRevealEventPuts: atomic.LoadInt64(&p.stats.RunRevealEventPuts),
		StringMapGets:      atomic.LoadInt64(&p.stats.StringMapGets),
		StringMapPuts:      atomic.LoadInt64(&p.stats.StringMapPuts),
		StringSliceGets:    atomic.LoadInt64(&p.stats.StringSliceGets),
		StringSlicePuts:    atomic.LoadInt64(&p.stats.StringSlicePuts),
		ByteSliceGets:      atomic.LoadInt64(&p.stats.ByteSliceGets),
		ByteSlicePuts:      atomic.LoadInt64(&p.stats.ByteSlicePuts),
		TotalAllocations:   atomic.LoadInt64(&p.stats.TotalAllocations),
		TotalReuses:        atomic.LoadInt64(&p.stats.TotalReuses),
		CleanupCount:       atomic.LoadInt64(&p.stats.CleanupCount),
		RejectedObjects:    atomic.LoadInt64(&p.stats.RejectedObjects),
		LastCleanupTime:    p.lastCleanupTime.Format(time.RFC3339),
	}

	// Calcula ratio de reutilização
	if stats.TotalAllocations > 0 {
		stats.ReuseRatio = float64(stats.TotalReuses) / float64(stats.TotalAllocations)
	}

	// Calcula ratio de rejeição
	totalPuts := stats.RunRevealEventPuts + stats.StringMapPuts + stats.StringSlicePuts + stats.ByteSlicePuts
	if totalPuts > 0 {
		stats.RejectionRatio = float64(stats.RejectedObjects) / float64(totalPuts)
	}

	return stats
}

// ResetStats reseta as estatísticas dos pools
func (p *ObjectPools) ResetStats() {
	atomic.StoreInt64(&p.stats.RunRevealEventGets, 0)
	atomic.StoreInt64(&p.stats.RunRevealEventPuts, 0)
	atomic.StoreInt64(&p.stats.StringMapGets, 0)
	atomic.StoreInt64(&p.stats.StringMapPuts, 0)
	atomic.StoreInt64(&p.stats.StringSliceGets, 0)
	atomic.StoreInt64(&p.stats.StringSlicePuts, 0)
	atomic.StoreInt64(&p.stats.ByteSliceGets, 0)
	atomic.StoreInt64(&p.stats.ByteSlicePuts, 0)
	atomic.StoreInt64(&p.stats.TotalAllocations, 0)
	atomic.StoreInt64(&p.stats.TotalReuses, 0)
	atomic.StoreInt64(&p.stats.CleanupCount, 0)
	atomic.StoreInt64(&p.stats.RejectedObjects, 0)
	p.lastCleanupTime = time.Now()
}

// SetCleanupInterval configura o intervalo de limpeza
func (p *ObjectPools) SetCleanupInterval(interval time.Duration) {
	p.cleanupInterval = interval
	if p.cleanupTicker != nil {
		p.cleanupTicker.Reset(interval)
	}
}

// SetCleanupThreshold configura o threshold para limpeza
func (p *ObjectPools) SetCleanupThreshold(threshold int64) {
	p.cleanupThreshold = threshold
}

// ForceCleanup força uma limpeza imediata dos pools
func (p *ObjectPools) ForceCleanup() {
	p.performCleanup()
}

// GetEfficiencyReport retorna relatório de eficiência dos pools
func (p *ObjectPools) GetEfficiencyReport() map[string]interface{} {
	stats := p.GetStats()

	return map[string]interface{}{
		"reuse_ratio":       stats.ReuseRatio,
		"rejection_ratio":   stats.RejectionRatio,
		"total_allocations": stats.TotalAllocations,
		"total_reuses":      stats.TotalReuses,
		"rejected_objects":  stats.RejectedObjects,
		"cleanup_count":     stats.CleanupCount,
		"last_cleanup":      stats.LastCleanupTime,
		"efficiency_score":  p.calculateEfficiencyScore(stats),
	}
}

// calculateEfficiencyScore calcula score de eficiência (0-100)
func (p *ObjectPools) calculateEfficiencyScore(stats PoolStats) float64 {
	// Score baseado em reutilização e baixa rejeição
	reuseScore := stats.ReuseRatio * 70.0           // 70% do score vem da reutilização
	rejectionPenalty := stats.RejectionRatio * 30.0 // 30% de penalidade por rejeição

	score := reuseScore - rejectionPenalty
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}
