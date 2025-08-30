package health

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"run-reveal-logging-worker/internal/database"

	"github.com/sirupsen/logrus"
)

// HealthChecker representa o verificador de saúde da aplicação
type HealthChecker struct {
	db     *database.DB
	logger *logrus.Logger
}

// HealthStatus representa o status de saúde
type HealthStatus struct {
	Status    string           `json:"status"`
	Timestamp time.Time        `json:"timestamp"`
	Version   string           `json:"version"`
	Checks    map[string]Check `json:"checks"`
}

// Check representa uma verificação individual
type Check struct {
	Status  string        `json:"status"`
	Message string        `json:"message,omitempty"`
	Latency time.Duration `json:"latency,omitempty"`
}

// New cria um novo verificador de saúde
func New(db *database.DB, logger *logrus.Logger) *HealthChecker {
	return &HealthChecker{
		db:     db,
		logger: logger,
	}
}

// StartHealthServer inicia o servidor de health check
func (h *HealthChecker) StartHealthServer(port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.healthHandler)
	mux.HandleFunc("/ready", h.readinessHandler)
	mux.HandleFunc("/live", h.livenessHandler)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	h.logger.Infof("Health check server iniciado na porta %d", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		h.logger.Errorf("Erro no servidor de health check: %v", err)
	}
}

// healthHandler retorna o status completo de saúde
func (h *HealthChecker) healthHandler(w http.ResponseWriter, r *http.Request) {
	status := h.GetHealthStatus()

	w.Header().Set("Content-Type", "application/json")

	if status.Status == "healthy" {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(status)
}

// readinessHandler verifica se a aplicação está pronta para receber tráfego
func (h *HealthChecker) readinessHandler(w http.ResponseWriter, r *http.Request) {
	// Verifica apenas a conexão com o banco
	if err := h.checkDatabase(); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "not ready",
			"error":  err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ready",
	})
}

// livenessHandler verifica se a aplicação está viva
func (h *HealthChecker) livenessHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "alive",
	})
}

// GetHealthStatus retorna o status completo de saúde
func (h *HealthChecker) GetHealthStatus() HealthStatus {
	checks := make(map[string]Check)
	overallStatus := "healthy"

	// Verifica banco de dados
	dbCheck := h.performDatabaseCheck()
	checks["database"] = dbCheck
	if dbCheck.Status != "healthy" {
		overallStatus = "unhealthy"
	}

	// Verifica espaço em disco (simplificado)
	diskCheck := h.performDiskCheck()
	checks["disk"] = diskCheck
	if diskCheck.Status != "healthy" {
		overallStatus = "unhealthy"
	}

	return HealthStatus{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Version:   "1.0.0", // Pode ser injetado via build
		Checks:    checks,
	}
}

// performDatabaseCheck verifica a saúde do banco de dados
func (h *HealthChecker) performDatabaseCheck() Check {
	start := time.Now()

	if err := h.checkDatabase(); err != nil {
		return Check{
			Status:  "unhealthy",
			Message: err.Error(),
			Latency: time.Since(start),
		}
	}

	return Check{
		Status:  "healthy",
		Latency: time.Since(start),
	}
}

// performDiskCheck verifica o espaço em disco (simplificado)
func (h *HealthChecker) performDiskCheck() Check {
	// Implementação simplificada - em produção, verificar espaço real
	return Check{
		Status: "healthy",
	}
}

// checkDatabase verifica a conexão com o banco de dados
func (h *HealthChecker) checkDatabase() error {
	// Tenta buscar o evento mais recente
	_, err := h.db.GetLatestEventTime()
	if err != nil {
		return fmt.Errorf("falha na conexão com banco de dados: %w", err)
	}

	return nil
}
