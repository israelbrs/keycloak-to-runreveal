package worker

import (
	"sync"
	"testing"
	"time"

	"run-reveal-logging-worker/internal/config"
	"run-reveal-logging-worker/internal/models"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWorkerPool testa o funcionamento básico do worker pool
func TestWorkerPool(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduz logs durante testes
	
	pool := NewWorkerPool(2, 10, logger)
	pool.Start()
	defer pool.Stop()
	
	// Cria jobs de teste
	var wg sync.WaitGroup
	results := make([]Result, 0, 5)
	var resultsMu sync.Mutex
	
	// Submete jobs
	for i := 0; i < 5; i++ {
		job := &TestJob{ID: i}
		success := pool.Submit(job)
		assert.True(t, success, "Job deveria ser submetido com sucesso")
	}
	
	// Coleta resultados
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			result, ok := pool.GetResultBlocking()
			if !ok {
				break
			}
			resultsMu.Lock()
			results = append(results, result)
			resultsMu.Unlock()
		}
	}()
	
	// Espera resultados
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		// OK
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout esperando resultados")
	}
	
	// Verifica resultados
	assert.Len(t, results, 5, "Deveria ter 5 resultados")
	for _, result := range results {
		assert.True(t, result.IsSuccess(), "Resultado deveria ser sucesso")
	}
}

// TestJob job de teste simples
type TestJob struct {
	ID int
}

func (j *TestJob) Process() Result {
	// Simula processamento
	time.Sleep(10 * time.Millisecond)
	return &TestResult{ID: j.ID, Success: true}
}

func (j *TestJob) GetID() string {
	return string(rune(j.ID))
}

// TestResult resultado de teste
type TestResult struct {
	ID      int
	Success bool
	Error   error
}

func (r *TestResult) GetID() string {
	return string(rune(r.ID))
}

func (r *TestResult) GetError() error {
	return r.Error
}

func (r *TestResult) IsSuccess() bool {
	return r.Success
}

// TestEventConversionJob testa conversão de eventos
func TestEventConversionJob(t *testing.T) {
	pools := NewObjectPools()
	defer pools.Stop()
	
	// Cria evento de teste
	keycloakEvent := &models.KeycloakEvent{
		ID:        "test-id",
		Type:      "LOGIN",
		UserID:    "user-123",
		IPAddress: "192.168.1.1",
		EventTime: time.Now().Unix() * 1000,
	}
	
	// Função de conversão de teste
	convertFunc := func(kc *models.KeycloakEvent, rr *models.RunRevealEvent) error {
		rr.EventID = kc.ID
		rr.EventName = kc.Type
		rr.SrcIP = kc.IPAddress
		rr.EventTime = time.Unix(kc.EventTime/1000, 0)
		return nil
	}
	
	// Cria job de conversão
	job := &EventConversionJob{
		ID:          "test-conversion",
		Event:       keycloakEvent,
		Pools:       pools,
		ConvertFunc: convertFunc,
	}
	
	// Executa conversão
	result := job.Process()
	
	// Verifica resultado
	assert.True(t, result.IsSuccess(), "Conversão deveria ser bem-sucedida")
	assert.NoError(t, result.GetError(), "Não deveria haver erro")
	
	convResult, ok := result.(*EventConversionResult)
	require.True(t, ok, "Resultado deveria ser EventConversionResult")
	
	assert.Equal(t, "test-id", convResult.ConvertedEvent.EventID)
	assert.Equal(t, "LOGIN", convResult.ConvertedEvent.EventName)
	assert.Equal(t, "192.168.1.1", convResult.ConvertedEvent.SrcIP)
	
	// Retorna evento para o pool
	pools.PutRunRevealEvent(convResult.ConvertedEvent)
}

// TestResourceMonitor testa o monitor de recursos
func TestResourceMonitor(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)
	
	monitor := NewResourceMonitor(100, 80.0, 100*time.Millisecond, logger)
	
	var receivedStats []ResourceStats
	var statsMu sync.Mutex
	
	callback := func(stats ResourceStats) {
		statsMu.Lock()
		receivedStats = append(receivedStats, stats)
		statsMu.Unlock()
	}
	
	monitor.Start(callback)
	defer monitor.Stop()
	
	// Espera algumas coletas
	time.Sleep(300 * time.Millisecond)
	
	statsMu.Lock()
	statsCount := len(receivedStats)
	statsMu.Unlock()
	
	assert.Greater(t, statsCount, 0, "Deveria ter coletado algumas estatísticas")
	
	if statsCount > 0 {
		statsMu.Lock()
		lastStats := receivedStats[statsCount-1]
		statsMu.Unlock()
		
		assert.GreaterOrEqual(t, lastStats.MemoryUsageMB, 0.0, "Uso de memória deveria ser >= 0")
		assert.GreaterOrEqual(t, lastStats.CPUUsagePercent, 0.0, "Uso de CPU deveria ser >= 0")
		assert.Greater(t, lastStats.NumGoroutines, 0, "Deveria ter goroutines ativas")
	}
}

// TestObjectPoolsConcurrency testa pools sob concorrência
func TestObjectPoolsConcurrency(t *testing.T) {
	pools := NewObjectPools()
	defer pools.Stop()
	
	const numGoroutines = 10
	const operationsPerGoroutine = 100
	
	var wg sync.WaitGroup
	
	// Testa RunRevealEvent pool
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				event := pools.GetRunRevealEvent()
				assert.NotNil(t, event, "Evento não deveria ser nil")
				
				// Simula uso
				event.EventID = "test"
				event.EventName = "TEST_EVENT"
				
				pools.PutRunRevealEvent(event)
			}
		}()
	}
	
	// Testa StringMap pool
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				m := pools.GetStringMap()
				assert.NotNil(t, m, "Map não deveria ser nil")
				assert.Len(t, m, 0, "Map deveria estar vazio")
				
				// Simula uso
				m["key"] = "value"
				
				pools.PutStringMap(m)
			}
		}()
	}
	
	wg.Wait()
	
	// Verifica estatísticas
	stats := pools.GetStats()
	assert.Equal(t, int64(numGoroutines*operationsPerGoroutine), stats.RunRevealEventGets)
	assert.Equal(t, int64(numGoroutines*operationsPerGoroutine), stats.RunRevealEventPuts)
	assert.Equal(t, int64(numGoroutines*operationsPerGoroutine), stats.StringMapGets)
	assert.Equal(t, int64(numGoroutines*operationsPerGoroutine), stats.StringMapPuts)
	assert.Greater(t, stats.ReuseRatio, 0.0, "Deveria ter alguma reutilização")
}

// BenchmarkWorkerPool benchmark do worker pool
func BenchmarkWorkerPool(b *testing.B) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)
	
	pool := NewWorkerPool(4, 100, logger)
	pool.Start()
	defer pool.Stop()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		job := &TestJob{ID: i}
		pool.Submit(job)
		
		// Coleta resultado
		pool.GetResult()
	}
}

// BenchmarkObjectPools benchmark dos object pools
func BenchmarkObjectPools(b *testing.B) {
	pools := NewObjectPools()
	defer pools.Stop()
	
	b.ResetTimer()
	
	b.Run("RunRevealEvent", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			event := pools.GetRunRevealEvent()
			event.EventID = "test"
			pools.PutRunRevealEvent(event)
		}
	})
	
	b.Run("StringMap", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			m := pools.GetStringMap()
			m["key"] = "value"
			pools.PutStringMap(m)
		}
	})
}

// TestMetricsCollector testa o coletor de métricas
func TestMetricsCollector(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	collector := NewMetricsCollector(100*time.Millisecond, logger)
	collector.Start()
	defer collector.Stop()

	// Registra alguns eventos
	for i := 0; i < 10; i++ {
		collector.RecordEvent(true, 10*time.Millisecond)
	}

	// Registra alguns erros
	for i := 0; i < 2; i++ {
		collector.RecordEvent(false, 5*time.Millisecond)
	}

	// Registra métricas de componente
	collector.RecordComponentMetric("test_component", true, 15*time.Millisecond)
	collector.RecordComponentMetric("test_component", true, 20*time.Millisecond)

	// Gera relatório
	resourceStats := ResourceStats{
		MemoryUsageMB:   50.0,
		CPUUsagePercent: 25.0,
		NumGoroutines:   10,
	}

	poolStats := PoolStats{
		TotalAllocations: 100,
		TotalReuses:      80,
		ReuseRatio:       0.8,
	}

	report := collector.GetReport(resourceStats, poolStats)

	// Verifica relatório
	assert.Equal(t, int64(12), report.TotalEvents, "Total de eventos deveria ser 12")
	assert.Equal(t, int64(10), report.ProcessedEvents, "Eventos processados deveria ser 10")
	assert.Equal(t, int64(2), report.ErrorCount, "Erros deveria ser 2")
	assert.InDelta(t, 83.33, report.SuccessRate, 0.1, "Taxa de sucesso deveria ser ~83.33%")

	// Verifica métricas de componente
	assert.Contains(t, report.Components, "test_component")
	component := report.Components["test_component"]
	assert.Equal(t, int64(2), component.ProcessedItems)
	assert.InDelta(t, 17.5, component.AvgTime, 0.1, "Tempo médio deveria ser ~17.5ms")
}

// BenchmarkParallelProcessing benchmark de processamento paralelo vs sequencial
func BenchmarkParallelProcessing(b *testing.B) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	pools := NewObjectPools()
	defer pools.Stop()

	// Função de conversão de teste
	convertFunc := func(kc *models.KeycloakEvent, rr *models.RunRevealEvent) error {
		rr.EventID = kc.ID
		rr.EventName = kc.Type
		rr.SrcIP = kc.IPAddress
		rr.EventTime = time.Unix(kc.EventTime/1000, 0)
		// Simula processamento mais pesado
		time.Sleep(100 * time.Microsecond)
		return nil
	}

	// Cria eventos de teste
	events := make([]*models.KeycloakEvent, 1000)
	for i := 0; i < 1000; i++ {
		events[i] = &models.KeycloakEvent{
			ID:        string(rune(i)),
			Type:      "LOGIN",
			UserID:    "user-123",
			IPAddress: "192.168.1.1",
			EventTime: time.Now().Unix() * 1000,
		}
	}

	b.Run("Sequential", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for _, event := range events {
				runRevealEvent := pools.GetRunRevealEvent()
				convertFunc(event, runRevealEvent)
				pools.PutRunRevealEvent(runRevealEvent)
			}
		}
	})

	b.Run("Parallel-2Workers", func(b *testing.B) {
		benchmarkParallelWorkers(b, events, convertFunc, pools, 2, logger)
	})

	b.Run("Parallel-4Workers", func(b *testing.B) {
		benchmarkParallelWorkers(b, events, convertFunc, pools, 4, logger)
	})

	b.Run("Parallel-8Workers", func(b *testing.B) {
		benchmarkParallelWorkers(b, events, convertFunc, pools, 8, logger)
	})
}

// benchmarkParallelWorkers executa benchmark com número específico de workers
func benchmarkParallelWorkers(
	b *testing.B,
	events []*models.KeycloakEvent,
	convertFunc func(*models.KeycloakEvent, *models.RunRevealEvent) error,
	pools *ObjectPools,
	numWorkers int,
	logger *logrus.Logger,
) {
	for i := 0; i < b.N; i++ {
		pool := NewWorkerPool(numWorkers, len(events), logger)
		pool.Start()

		// Submete jobs
		for j, event := range events {
			job := &EventConversionJob{
				ID:          string(rune(j)),
				Event:       event,
				Pools:       pools,
				ConvertFunc: convertFunc,
			}
			pool.Submit(job)
		}

		// Coleta resultados
		for j := 0; j < len(events); j++ {
			result, ok := pool.GetResultBlocking()
			if !ok {
				break
			}
			if convResult, ok := result.(*EventConversionResult); ok && convResult.ConvertedEvent != nil {
				pools.PutRunRevealEvent(convResult.ConvertedEvent)
			}
		}

		pool.Stop()
	}
}

// TestTodayOnlyModeParallelism testa paralelismo específico para today_only_mode
func TestTodayOnlyModeParallelism(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	// Testa diferentes configurações de today_only_mode
	testCases := []struct {
		name           string
		enableParallel bool
		autoSelect     bool
		minPipeline    int
		minWorkers     int
		expectedStrategy string
	}{
		{
			name:           "Parallelism Disabled",
			enableParallel: false,
			autoSelect:     false,
			expectedStrategy: "sequential",
		},
		{
			name:           "Auto Select Pipeline",
			enableParallel: true,
			autoSelect:     true,
			minPipeline:    100,
			minWorkers:     50,
			expectedStrategy: "pipeline", // Para 1000+ eventos
		},
		{
			name:           "Auto Select Workers",
			enableParallel: true,
			autoSelect:     true,
			minPipeline:    2000,
			minWorkers:     50,
			expectedStrategy: "workers", // Para 100-1999 eventos
		},
		{
			name:           "Auto Select Optimized",
			enableParallel: true,
			autoSelect:     true,
			minPipeline:    2000,
			minWorkers:     2000,
			expectedStrategy: "optimized", // Para <100 eventos
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Mock de configuração
			config := &config.Config{
				Worker: config.WorkerConfig{
					TodayOnlyMode: true,
					Parallelism: config.ParallelismConfig{
						EnablePipeline: true,
						TodayOnlyOptimizations: config.TodayOnlyConfig{
							EnableParallelism:    tc.enableParallel,
							AutoSelectStrategy:   tc.autoSelect,
							MinEventsForPipeline: tc.minPipeline,
							MinEventsForWorkers:  tc.minWorkers,
							MaxBatchSize:         500,
							OptimizedWorkers:     2,
						},
					},
				},
			}

			// Mock de worker (simplificado para teste)
			worker := &Worker{
				config: config,
				logger: logger,
			}

			// Testa decisão de estratégia
			shouldUseParallel := worker.shouldUseParallelProcessingForToday()

			if tc.enableParallel {
				assert.True(t, shouldUseParallel, "Deveria usar paralelismo quando habilitado")
			} else {
				assert.False(t, shouldUseParallel, "Não deveria usar paralelismo quando desabilitado")
			}
		})
	}
}

// TestTodayOnlyConfigDefaults testa valores padrão das configurações
func TestTodayOnlyConfigDefaults(t *testing.T) {
	// Carrega configuração do arquivo de exemplo para testar valores padrão
	cfg, err := config.LoadFromJSON("../../config.json.example")
	require.NoError(t, err, "Deveria carregar configuração de exemplo")

	todayConfig := cfg.Worker.Parallelism.TodayOnlyOptimizations

	// Verifica valores padrão do arquivo de exemplo
	assert.True(t, todayConfig.EnableParallelism, "EnableParallelism no exemplo")
	assert.True(t, todayConfig.AutoSelectStrategy, "AutoSelectStrategy no exemplo")
	assert.Equal(t, 1000, todayConfig.MinEventsForPipeline, "MinEventsForPipeline no exemplo")
	assert.Equal(t, 100, todayConfig.MinEventsForWorkers, "MinEventsForWorkers no exemplo")
	assert.Equal(t, 500, todayConfig.MaxBatchSize, "MaxBatchSize no exemplo")
	assert.Equal(t, 2, todayConfig.OptimizedWorkers, "OptimizedWorkers no exemplo")
}
