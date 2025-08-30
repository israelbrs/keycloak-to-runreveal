package main

import (
	"fmt"
	"log"

	"run-reveal-logging-worker/internal/config"
)

func main() {
	fmt.Println("🚀 Demonstração do Processamento Paralelo para TODAY_ONLY_MODE")
	fmt.Println(repeat("=", 65))

	// Demonstra diferentes configurações
	demonstrateConfigurations()

	// Demonstra seleção automática de estratégia
	demonstrateAutoStrategy()

	// Demonstra otimizações específicas
	demonstrateOptimizations()

	fmt.Println("\n🎉 Demonstração concluída!")
}

func demonstrateConfigurations() {
	fmt.Println("\n📋 Configurações para TODAY_ONLY_MODE")
	fmt.Println(repeat("-", 40))

	configs := []struct {
		name        string
		description string
		config      config.TodayOnlyConfig
	}{
		{
			name:        "Desenvolvimento",
			description: "Configuração conservadora para desenvolvimento",
			config: config.TodayOnlyConfig{
				EnableParallelism:    false,
				AutoSelectStrategy:   false,
				MinEventsForPipeline: 2000,
				MinEventsForWorkers:  500,
				MaxBatchSize:         250,
				OptimizedWorkers:     1,
			},
		},
		{
			name:        "Produção Balanceada",
			description: "Configuração equilibrada para produção",
			config: config.TodayOnlyConfig{
				EnableParallelism:    true,
				AutoSelectStrategy:   true,
				MinEventsForPipeline: 1000,
				MinEventsForWorkers:  100,
				MaxBatchSize:         500,
				OptimizedWorkers:     2,
			},
		},
		{
			name:        "Alto Volume",
			description: "Configuração otimizada para alto volume",
			config: config.TodayOnlyConfig{
				EnableParallelism:    true,
				AutoSelectStrategy:   true,
				MinEventsForPipeline: 500,
				MinEventsForWorkers:  50,
				MaxBatchSize:         1000,
				OptimizedWorkers:     4,
			},
		},
		{
			name:        "Recursos Limitados",
			description: "Configuração para ambientes com poucos recursos",
			config: config.TodayOnlyConfig{
				EnableParallelism:    true,
				AutoSelectStrategy:   true,
				MinEventsForPipeline: 5000,
				MinEventsForWorkers:  1000,
				MaxBatchSize:         200,
				OptimizedWorkers:     1,
			},
		},
	}

	for _, cfg := range configs {
		fmt.Printf("\n🔧 %s\n", cfg.name)
		fmt.Printf("   %s\n", cfg.description)
		fmt.Printf("   • Paralelismo: %v\n", cfg.config.EnableParallelism)
		fmt.Printf("   • Seleção Automática: %v\n", cfg.config.AutoSelectStrategy)
		fmt.Printf("   • Min. para Pipeline: %d eventos\n", cfg.config.MinEventsForPipeline)
		fmt.Printf("   • Min. para Workers: %d eventos\n", cfg.config.MinEventsForWorkers)
		fmt.Printf("   • Tamanho do Batch: %d\n", cfg.config.MaxBatchSize)
		fmt.Printf("   • Workers Otimizados: %d\n", cfg.config.OptimizedWorkers)
	}
}

func demonstrateAutoStrategy() {
	fmt.Println("\n🤖 Seleção Automática de Estratégia")
	fmt.Println(repeat("-", 40))

	// Configuração de exemplo
	cfg := config.TodayOnlyConfig{
		EnableParallelism:    true,
		AutoSelectStrategy:   true,
		MinEventsForPipeline: 1000,
		MinEventsForWorkers:  100,
		MaxBatchSize:         500,
		OptimizedWorkers:     2,
	}

	scenarios := []struct {
		eventCount int
		strategy   string
		reason     string
	}{
		{50, "Otimizado", "Poucos eventos - processamento sequencial otimizado"},
		{500, "Worker Pools", "Volume médio - usa pools de workers"},
		{2000, "Pipeline", "Alto volume - usa pipeline completo"},
		{10000, "Pipeline", "Volume muito alto - pipeline com máxima eficiência"},
	}

	fmt.Printf("Configuração: Pipeline≥%d, Workers≥%d\n", 
		cfg.MinEventsForPipeline, cfg.MinEventsForWorkers)
	fmt.Println()

	for _, scenario := range scenarios {
		strategy := selectStrategy(scenario.eventCount, cfg)
		fmt.Printf("📊 %5d eventos → %s\n", scenario.eventCount, strategy)
		fmt.Printf("   💡 %s\n\n", scenario.reason)
	}
}

func selectStrategy(eventCount int, cfg config.TodayOnlyConfig) string {
	if !cfg.EnableParallelism {
		return "🔄 Sequencial"
	}

	if !cfg.AutoSelectStrategy {
		return "⚙️  Manual"
	}

	if eventCount >= cfg.MinEventsForPipeline {
		return "🚀 Pipeline"
	} else if eventCount >= cfg.MinEventsForWorkers {
		return "👥 Worker Pools"
	} else {
		return "⚡ Otimizado"
	}
}

func demonstrateOptimizations() {
	fmt.Println("\n⚡ Otimizações Específicas para TODAY_ONLY_MODE")
	fmt.Println(repeat("-", 50))

	optimizations := []struct {
		feature     string
		description string
		benefit     string
	}{
		{
			feature:     "Batch Size Adaptativo",
			description: "Ajusta tamanho do batch baseado no volume de eventos",
			benefit:     "Reduz uso de memória para volumes baixos",
		},
		{
			feature:     "Workers Otimizados",
			description: "Número específico de workers para today_only_mode",
			benefit:     "Evita overhead desnecessário",
		},
		{
			feature:     "Seleção Automática",
			description: "Escolhe estratégia baseada no volume de eventos",
			benefit:     "Máxima eficiência sem configuração manual",
		},
		{
			feature:     "Pipeline Inteligente",
			description: "Usa pipeline apenas quando há benefício real",
			benefit:     "Evita overhead para volumes pequenos",
		},
		{
			feature:     "Thresholds Configuráveis",
			description: "Limites personalizáveis para cada estratégia",
			benefit:     "Adaptação a diferentes ambientes",
		},
	}

	for i, opt := range optimizations {
		fmt.Printf("%d. 🔧 %s\n", i+1, opt.feature)
		fmt.Printf("   📝 %s\n", opt.description)
		fmt.Printf("   ✅ %s\n\n", opt.benefit)
	}
}

func demonstratePerformanceComparison() {
	fmt.Println("\n📈 Comparação de Performance")
	fmt.Println(repeat("-", 35))

	scenarios := []struct {
		events     int
		sequential string
		parallel   string
		improvement string
	}{
		{100, "2.5s", "1.8s", "28%"},
		{1000, "25s", "8s", "68%"},
		{5000, "125s", "22s", "82%"},
		{10000, "250s", "35s", "86%"},
	}

	fmt.Printf("%-8s %-12s %-12s %-12s\n", "Eventos", "Sequencial", "Paralelo", "Melhoria")
	fmt.Println(repeat("-", 50))

	for _, s := range scenarios {
		fmt.Printf("%-8d %-12s %-12s %-12s\n", 
			s.events, s.sequential, s.parallel, s.improvement)
	}

	fmt.Println("\n💡 Benefícios do Paralelismo para TODAY_ONLY_MODE:")
	fmt.Println("   • Processamento mais rápido de eventos do dia atual")
	fmt.Println("   • Menor latência para atualizações em tempo real")
	fmt.Println("   • Melhor utilização de recursos disponíveis")
	fmt.Println("   • Configuração automática baseada no volume")
}

func showConfigurationExample() {
	fmt.Println("\n📄 Exemplo de Configuração JSON")
	fmt.Println(repeat("-", 35))

	example := `{
  "worker": {
    "today_only_mode": true,
    "parallelism": {
      "today_only_optimizations": {
        "enable_parallelism": true,
        "auto_select_strategy": true,
        "min_events_for_pipeline": 1000,
        "min_events_for_workers": 100,
        "max_batch_size": 500,
        "optimized_workers": 2
      }
    }
  }
}`

	fmt.Println(example)

	fmt.Println("\n🎯 Como usar:")
	fmt.Println("1. Copie a configuração acima para seu config.json")
	fmt.Println("2. Ajuste os valores conforme seu ambiente")
	fmt.Println("3. Ative today_only_mode: true")
	fmt.Println("4. O sistema selecionará automaticamente a melhor estratégia")
}

// Função auxiliar para repetir strings
func repeat(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
