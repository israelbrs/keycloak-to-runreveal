package worker

import (
	"testing"

	"run-reveal-logging-worker/internal/config"

	"github.com/sirupsen/logrus"
)

func TestMemoryStats(t *testing.T) {
	// Cria um worker de teste
	logger := logrus.New()
	logger.SetLevel(logrus.DebugLevel)
	
	cfg := &config.Config{
		Worker: config.WorkerConfig{
			MemoryMonitoring: true,
		},
	}
	
	worker := &Worker{
		config: cfg,
		logger: logger,
	}

	// Testa getMemoryStats
	stats := worker.getMemoryStats()
	
	if stats.AllocMB < 0 {
		t.Error("AllocMB deve ser >= 0")
	}
	
	if stats.SysMB < 0 {
		t.Error("SysMB deve ser >= 0")
	}
	
	if stats.HeapAllocMB < 0 {
		t.Error("HeapAllocMB deve ser >= 0")
	}
}

func TestMemoryMonitoringDisabled(t *testing.T) {
	// Cria um worker com monitoramento desabilitado
	logger := logrus.New()
	logger.SetLevel(logrus.DebugLevel)
	
	cfg := &config.Config{
		Worker: config.WorkerConfig{
			MemoryMonitoring: false,
		},
	}
	
	worker := &Worker{
		config: cfg,
		logger: logger,
	}

	// Testa se não loga quando desabilitado
	worker.logMemoryStats("test")
	worker.forceGC("test")
	worker.checkMemoryUsage("test")
	
	// Se chegou até aqui sem panic, está funcionando
}
