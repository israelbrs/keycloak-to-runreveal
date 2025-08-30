package main

import (
	"fmt"
	"log"
	"time"

	"run-reveal-logging-worker/internal/worker"

	"github.com/sirupsen/logrus"
)

func main() {
	// Cria logger
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Cria pools otimizados
	pools := worker.NewObjectPoolsWithLogger(logger)
	defer pools.Stop()

	fmt.Println("🚀 Demonstração dos Object Pools Otimizados")
	fmt.Println(repeat("=", 50))

	// Demonstra uso básico
	demonstrateBasicUsage(pools)

	// Demonstra eficiência
	demonstrateEfficiency(pools)

	// Demonstra configuração
	demonstrateConfiguration(pools)

	// Mostra relatório final
	showFinalReport(pools)
}

func demonstrateBasicUsage(pools *worker.ObjectPools) {
	fmt.Println("\n📋 Uso Básico dos Pools")
	fmt.Println(repeat("-", 30))

	// Usa RunRevealEvent pool
	event := pools.GetRunRevealEvent()
	event.EventID = "test-123"
	event.EventName = "LOGIN"
	event.SrcIP = "192.168.1.1"
	event.Actor["user_id"] = "user-456"
	event.Tags["environment"] = "production"

	fmt.Printf("✅ Evento criado: %s (%s)\n", event.EventID, event.EventName)

	// Retorna para o pool
	pools.PutRunRevealEvent(event)
	fmt.Println("♻️  Evento retornado ao pool")

	// Usa StringMap pool
	metadata := pools.GetStringMap()
	metadata["key1"] = "value1"
	metadata["key2"] = "value2"
	fmt.Printf("✅ Map criado com %d entradas\n", len(metadata))

	pools.PutStringMap(metadata)
	fmt.Println("♻️  Map retornado ao pool")

	// Usa ByteSlice pool
	buffer := pools.GetByteSlice()
	buffer = append(buffer, []byte("Hello, World!")...)
	fmt.Printf("✅ Buffer criado com %d bytes\n", len(buffer))

	pools.PutByteSlice(buffer)
	fmt.Println("♻️  Buffer retornado ao pool")
}

func demonstrateEfficiency(pools *worker.ObjectPools) {
	fmt.Println("\n📊 Demonstração de Eficiência")
	fmt.Println(repeat("-", 30))

	// Reset stats para medição limpa
	pools.ResetStats()

	// Simula uso intensivo
	const iterations = 1000
	start := time.Now()

	for i := 0; i < iterations; i++ {
		// Usa evento
		event := pools.GetRunRevealEvent()
		event.EventID = fmt.Sprintf("event-%d", i)
		event.EventName = "TEST_EVENT"
		pools.PutRunRevealEvent(event)

		// Usa map
		m := pools.GetStringMap()
		m["iteration"] = fmt.Sprintf("%d", i)
		pools.PutStringMap(m)

		// Usa slice
		slice := pools.GetStringSlice()
		slice = append(slice, "item1", "item2")
		pools.PutStringSlice(slice)
	}

	duration := time.Since(start)
	stats := pools.GetStats()

	fmt.Printf("⏱️  Processou %d objetos em %v\n", iterations*3, duration)
	fmt.Printf("📈 Taxa de reutilização: %.2f%%\n", stats.ReuseRatio*100)
	fmt.Printf("📉 Taxa de rejeição: %.2f%%\n", stats.RejectionRatio*100)
	fmt.Printf("🔄 Total de alocações: %d\n", stats.TotalAllocations)
	fmt.Printf("♻️  Total de reutilizações: %d\n", stats.TotalReuses)
}

func demonstrateConfiguration(pools *worker.ObjectPools) {
	fmt.Println("\n⚙️  Configuração Avançada")
	fmt.Println(repeat("-", 30))

	// Configura intervalo de limpeza
	pools.SetCleanupInterval(30 * time.Second)
	fmt.Println("✅ Intervalo de limpeza configurado para 30s")

	// Configura threshold de limpeza
	pools.SetCleanupThreshold(5000)
	fmt.Println("✅ Threshold de limpeza configurado para 5000 objetos")

	// Força limpeza
	fmt.Println("🧹 Executando limpeza forçada...")
	pools.ForceCleanup()

	stats := pools.GetStats()
	fmt.Printf("🧹 Limpezas executadas: %d\n", stats.CleanupCount)
	fmt.Printf("🕐 Última limpeza: %s\n", stats.LastCleanupTime)
}

func showFinalReport(pools *worker.ObjectPools) {
	fmt.Println("\n📋 Relatório Final de Eficiência")
	fmt.Println(repeat("=", 40))

	report := pools.GetEfficiencyReport()

	fmt.Printf("🎯 Score de Eficiência: %.1f/100\n", report["efficiency_score"])
	fmt.Printf("♻️  Taxa de Reutilização: %.2f%%\n", report["reuse_ratio"].(float64)*100)
	fmt.Printf("❌ Taxa de Rejeição: %.2f%%\n", report["rejection_ratio"].(float64)*100)
	fmt.Printf("📊 Total de Alocações: %d\n", report["total_allocations"])
	fmt.Printf("🔄 Total de Reutilizações: %d\n", report["total_reuses"])
	fmt.Printf("🚫 Objetos Rejeitados: %d\n", report["rejected_objects"])
	fmt.Printf("🧹 Limpezas Executadas: %d\n", report["cleanup_count"])

	// Interpretação do score
	score := report["efficiency_score"].(float64)
	var interpretation string
	switch {
	case score >= 90:
		interpretation = "🟢 Excelente - Pools muito eficientes"
	case score >= 70:
		interpretation = "🟡 Bom - Pools funcionando bem"
	case score >= 50:
		interpretation = "🟠 Regular - Considere ajustar configurações"
	default:
		interpretation = "🔴 Baixo - Pools precisam de otimização"
	}

	fmt.Printf("📈 Avaliação: %s\n", interpretation)

	fmt.Println("\n💡 Dicas de Otimização:")
	if report["rejection_ratio"].(float64) > 0.1 {
		fmt.Println("   • Alta taxa de rejeição - considere aumentar limites de tamanho")
	}
	if report["reuse_ratio"].(float64) < 0.5 {
		fmt.Println("   • Baixa reutilização - verifique padrões de uso")
	}
	if report["cleanup_count"].(int64) == 0 {
		fmt.Println("   • Nenhuma limpeza executada - considere reduzir threshold")
	}

	fmt.Println("\n🎉 Demonstração concluída!")
}

// Função auxiliar para repetir strings (Go não tem operador * para strings)
func repeat(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}

func init() {
	// Substitui a função * por repeat para compatibilidade
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
