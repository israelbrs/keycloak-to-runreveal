# Otimizações de Memória - RunReveal Logging Worker

## Resumo das Melhorias Implementadas

Com base na análise das estatísticas de memória, foram implementadas várias otimizações para reduzir o uso de memória e melhorar a performance do worker.

## Problemas Identificados

### Estatísticas Originais
- **Crescimento progressivo**: `total_alloc_mb` cresceu de 0.32MB para 634MB
- **Picos de memória**: ~1.3MB por dia processado
- **Muitas coletas de lixo**: Número de GCs aumentou significativamente (0 → 272)
- **Batch size alto**: 1000 eventos por batch causando picos de memória

## Otimizações Implementadas

### 1. Processamento em Lotes Otimizado
- **Redução do batch size**: Limitado a 500 eventos (era 1000)
- **Liberação frequente**: `events = nil` após cada batch
- **GC forçado**: A cada 5 batches ou batches grandes (>100 eventos)
- **Flush de buffer**: A cada 3 batches para liberar memória

### 2. Pool de Objetos (Object Pooling)
- **RunRevealEvent Pool**: Reutiliza estruturas de eventos
- **String Map Pool**: Reutiliza maps para actor e tags
- **String Slice Pool**: Reutiliza slices para resources
- **Byte Slice Pool**: Reutiliza buffers para JSON

**Benefícios:**
- Reduz alocações de memória
- Diminui pressão no garbage collector
- Melhora performance geral

### 3. Conversão de Eventos Otimizada
- **Pre-alocação de maps**: Capacidade inicial definida (actor: 5, tags: 8)
- **Verificação de JSON vazio**: Evita parse desnecessário de `{}`
- **Slice com capacidade**: Resources pré-alocado com capacidade 2
- **Verificação de strings vazias**: Evita adicionar valores vazios

### 4. Streaming de Escrita (Buffered I/O)
- **Buffer de 64KB**: Reduz operações de I/O
- **Flush periódico**: A cada 3 batches
- **Escrita em buffer**: Usa `bufio.Writer` em vez de escrita direta

### 5. Configurações de Garbage Collector
- **Memory Limit**: 50MB para trigger automático do GC
- **GC Percent**: 50% (mais agressivo que o padrão de 100%)
- **Coletas forçadas**: Estratégicamente posicionadas

## Configuração Recomendada

```json
{
  "worker": {
    "batch_size": 250,
    "memory_monitoring": true
  }
}
```

**Nota**: O batch_size foi reduzido para 250 (era 1000) para melhor controle de memória.

## Resultados Esperados

### Redução de Memória
- **Picos menores**: Batches menores = menos memória por vez
- **Liberação mais rápida**: Pools e GC otimizado
- **Menos alocações**: Reutilização de objetos

### Melhor Performance
- **I/O otimizado**: Buffer de escrita reduz syscalls
- **GC mais eficiente**: Configurações otimizadas
- **Menos fragmentação**: Pools reduzem alocações/desalocações

## Monitoramento

O sistema continua logando estatísticas de memória:
- `alloc_mb`: Memória atualmente alocada
- `total_alloc_mb`: Total de memória alocada (acumulativo)
- `heap_alloc_mb`: Memória heap alocada
- `num_gc`: Número de coletas de lixo

### Alertas Configurados
- **Warning**: Heap > 500MB
- **Critical**: Heap > 1GB (força GC de emergência)

## Próximos Passos

1. **Teste as otimizações** executando o worker
2. **Compare as estatísticas** com os logs anteriores
3. **Ajuste batch_size** se necessário (pode ir até 100 para casos extremos)
4. **Monitore performance** de I/O e processamento

## Comandos para Teste

```bash
# Compilar com otimizações
go build -ldflags="-s -w" -o worker cmd/worker/main.go

# Executar com monitoramento
./worker

# Monitorar uso de memória do processo
top -p $(pgrep worker)
```

## Configurações Avançadas de GC (Opcionais)

Se ainda houver problemas de memória, pode-se ajustar via variáveis de ambiente:

```bash
# GC mais agressivo
export GOGC=30

# Limite de memória do sistema
export GOMEMLIMIT=100MiB

# Debug de GC (apenas para desenvolvimento)
export GODEBUG=gctrace=1
```
