package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"run-reveal-logging-worker/internal/config"
	"run-reveal-logging-worker/internal/database"
	"run-reveal-logging-worker/internal/health"
	"run-reveal-logging-worker/internal/worker"

	"github.com/sirupsen/logrus"
)

// Variáveis de build (definidas via ldflags)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Parse de flags de linha de comando
	var showVersion = flag.Bool("version", false, "Show version information")
	var showHelp = flag.Bool("help", false, "Show help information")
	flag.Parse()

	// Mostra versão se solicitado
	if *showVersion {
		fmt.Printf("RunReveal Logging Worker\n")
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("Build Time: %s\n", BuildTime)
		fmt.Printf("Git Commit: %s\n", GitCommit)
		os.Exit(0)
	}

	// Mostra ajuda se solicitado
	if *showHelp {
		fmt.Printf("RunReveal Logging Worker - Keycloak Event Processor\n\n")
		fmt.Printf("Usage: %s [options]\n\n", os.Args[0])
		fmt.Printf("Options:\n")
		flag.PrintDefaults()
		fmt.Printf("\nConfiguration:\n")
		fmt.Printf("  The worker reads configuration from config.json in the current directory.\n")
		fmt.Printf("  Copy config.json.example to config.json and edit as needed.\n\n")
		fmt.Printf("Examples:\n")
		fmt.Printf("  %s                    # Run with default config.json\n", os.Args[0])
		fmt.Printf("  %s --version          # Show version information\n", os.Args[0])
		fmt.Printf("  %s --help             # Show this help\n", os.Args[0])
		os.Exit(0)
	}

	// Log de inicialização com informações de versão
	logrus.WithFields(logrus.Fields{
		"version":    Version,
		"build_time": BuildTime,
		"git_commit": GitCommit,
	}).Info("Iniciando RunReveal Logging Worker")

	// Carrega configurações
	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Erro ao carregar configurações: %v", err)
	}

	// Configura o logger
	logger := logrus.New()
	logger.SetLevel(cfg.Logging.Level)
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	logger.Info("Iniciando Run Reveal Logging Worker")

	if cfg.Database.Password == "" {
		logger.Fatal("DB_PASSWORD é obrigatório")
	}

	// Conecta ao banco de dados
	db, err := database.New(cfg)
	if err != nil {
		logger.Fatalf("Erro ao conectar com o banco de dados: %v", err)
	}
	defer db.Close()

	// Cria o worker
	w := worker.New(db, cfg, logger)

	// Cria o health checker
	healthChecker := health.New(db, logger)

	// Configura o contexto para graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Captura sinais do sistema
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Inicia o health check server em uma goroutine
	go func() {
		healthChecker.StartHealthServer(8176)
	}()

	// Inicia o worker em uma goroutine
	go func() {
		if err := w.Start(); err != nil {
			logger.Errorf("Erro no worker: %v", err)
			cancel()
		}
	}()

	// Aguarda sinal de parada
	select {
	case sig := <-sigChan:
		logger.Infof("Recebido sinal %v, parando worker...", sig)
		cancel()
	case <-ctx.Done():
		logger.Info("Contexto cancelado, parando worker...")
	}

	logger.Info("Worker parado")
}
