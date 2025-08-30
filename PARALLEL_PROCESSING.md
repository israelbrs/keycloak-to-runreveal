# 🚀 Processamento Paralelo - RunReveal Logging Worker

## 📋 Visão Geral

O RunReveal Logging Worker agora suporta processamento paralelo híbrido que combina múltiplas estratégias de paralelismo para maximizar a performance:

- **Paralelismo de Dias**: Processa múltiplos dias simultaneamente
- **Pipeline de Processamento**: Separa busca, conversão, serialização e escrita em stages paralelos
- **Worker Pools**: Pools de workers configuráveis para cada stage
- **Controle Adaptativo de Recursos**: Ajusta paralelismo baseado no uso de CPU e memória
- **Object Pools Otimizados**: Reutilização eficiente de objetos para reduzir GC

## 🏗️ Arquitetura

```
┌──────────────────────────────────────────────────────────────┐
│                    PARALLEL PROCESSING ARCHITECTURE          │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐       │
│  │    Day 1    │    │    Day 2    │    │    Day N    │       │
│  │ Processing  │    │ Processing  │    │ Processing  │       │
│  └─────────────┘    └─────────────┘    └─────────────┘       │
│         │                   │                   │            │
│         ▼                   ▼                   ▼            │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │              PIPELINE STAGES PER DAY                    │ │
│  │                                                         │ │
│  │  ┌─────────┐   ┌─────────┐   ┌─────────┐   ┌─────────┐  │ │
│  │  │  FETCH  │──▶│ PROCESS │──▶│SERIALIZE│──▶│  WRITE  │  │ │
│  │  │ STAGE   │   │ STAGE   │   │ STAGE   │   │ STAGE   │  │ │
│  │  └─────────┘   └─────────┘   └─────────┘   └─────────┘  │ │
│  │       │             │             │             │       │ │
│  │       ▼             ▼             ▼             ▼       │ │
│  │  ┌─────────┐   ┌─────────┐   ┌─────────┐   ┌─────────┐  │ │
│  │  │Worker 1 │   │Worker 1 │   │Worker 1 │   │Worker 1 │  │ │
│  │  │Worker 2 │   │Worker 2 │   │Worker 2 │   │Worker 2 │  │ │
│  │  │Worker N │   │Worker N │   │Worker N │   │Worker N │  │ │
│  │  └─────────┘   └─────────┘   └─────────┘   └─────────┘  │ │
│  └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

## ⚙️ Configuração

### Configuração Básica

```json
{
  "worker": {
    "parallelism": {
      "enable_day_parallelism": true,
      "max_concurrent_days": 3,
      "enable_pipeline": true,
      "pipeline_buffer_size": 100,
      "fetch_workers": 2,
      "process_workers": 4,
      "serialize_workers": 2,
      "write_workers": 2,
      "enable_resource_control": true,
      "max_memory_usage_mb": 512,
      "max_cpu_usage_percent": 80.0,
      "adaptive_scaling": true,
      "resource_check_interval": "5s"
    }
  }
}
```

### Parâmetros de Configuração

#### Paralelismo de Dias
- `enable_day_parallelism`: Habilita processamento paralelo de múltiplos dias
- `max_concurrent_days`: Número máximo de dias processados simultaneamente

#### Pipeline de Processamento
- `enable_pipeline`: Habilita pipeline de processamento em stages
- `pipeline_buffer_size`: Tamanho dos buffers entre stages

#### Worker Pools
- `fetch_workers`: Workers para busca de dados do banco
- `process_workers`: Workers para conversão de eventos
- `serialize_workers`: Workers para serialização JSON
- `write_workers`: Workers para escrita de arquivos

#### Controle de Recursos
- `enable_resource_control`: Habilita monitoramento automático de recursos
- `max_memory_usage_mb`: Limite de memória em MB
- `max_cpu_usage_percent`: Limite de CPU em %
- `adaptive_scaling`: Habilita ajuste automático de workers
- `resource_check_interval`: Intervalo de verificação de recursos

## 🎯 Cenários de Configuração

### 1. Desenvolvimento (Recursos Limitados)
```json
{
  "worker": {
    "parallelism": {
      "enable_day_parallelism": false,
      "max_concurrent_days": 1,
      "enable_pipeline": true,
      "pipeline_buffer_size": 50,
      "fetch_workers": 1,
      "process_workers": 2,
      "serialize_workers": 1,
      "write_workers": 1,
      "enable_resource_control": true,
      "max_memory_usage_mb": 256,
      "max_cpu_usage_percent": 60.0,
      "adaptive_scaling": false
    }
  }
}
```

### 2. Produção (Performance Máxima)
```json
{
  "worker": {
    "parallelism": {
      "enable_day_parallelism": true,
      "max_concurrent_days": 5,
      "enable_pipeline": true,
      "pipeline_buffer_size": 200,
      "fetch_workers": 4,
      "process_workers": 8,
      "serialize_workers": 4,
      "write_workers": 2,
      "enable_resource_control": true,
      "max_memory_usage_mb": 2048,
      "max_cpu_usage_percent": 85.0,
      "adaptive_scaling": true
    }
  }
}
```

### 3. Servidor Compartilhado (Conservador)
```json
{
  "worker": {
    "parallelism": {
      "enable_day_parallelism": true,
      "max_concurrent_days": 2,
      "enable_pipeline": true,
      "pipeline_buffer_size": 75,
      "fetch_workers": 2,
      "process_workers": 3,
      "serialize_workers": 2,
      "write_workers": 1,
      "enable_resource_control": true,
      "max_memory_usage_mb": 512,
      "max_cpu_usage_percent": 50.0,
      "adaptive_scaling": true
    }
  }
}
```

## 📊 Monitoramento e Métricas

### Métricas Disponíveis

O sistema coleta métricas detalhadas de performance:

- **Throughput**: Eventos/segundo, batches/segundo
- **Latência**: Tempo médio, mínimo e máximo de processamento
- **Recursos**: Uso de CPU, memória e goroutines
- **Pool Stats**: Taxa de reutilização de objetos
- **Componentes**: Métricas por stage do pipeline

### Logs de Monitoramento

```json
{
  "level": "info",
  "msg": "Métricas de performance",
  "events_per_second": 1250.5,
  "batches_per_second": 2.5,
  "total_events": 50000,
  "processed_events": 49850,
  "error_count": 150
}
```

### Relatório de Performance

```json
{
  "start_time": "2025-01-28T10:00:00Z",
  "duration": "5m30s",
  "total_events": 100000,
  "processed_events": 99500,
  "success_rate": 99.5,
  "events_per_second": 302.3,
  "avg_processing_time_ms": 3.2,
  "components": {
    "fetch": {
      "processed_items": 200,
      "avg_time_ms": 15.5,
      "throughput_per_sec": 36.4
    },
    "process": {
      "processed_items": 99500,
      "avg_time_ms": 2.8,
      "throughput_per_sec": 302.3
    }
  },
  "resource_stats": {
    "memory_usage_mb": 245.6,
    "cpu_usage_percent": 65.2,
    "num_goroutines": 25
  }
}
```

## 🔧 Tuning de Performance

### Diretrizes Gerais

1. **CPU-bound vs I/O-bound**:
   - Fetch workers: I/O-bound (poucos workers)
   - Process workers: CPU-bound (workers = núcleos CPU)
   - Serialize workers: CPU-bound moderado
   - Write workers: I/O-bound (poucos workers)

2. **Tamanho de Buffer**:
   - Buffers pequenos: Menor uso de memória, possível bloqueio
   - Buffers grandes: Maior uso de memória, melhor throughput

3. **Paralelismo de Dias**:
   - Poucos dias: Melhor para bancos pequenos
   - Muitos dias: Melhor para bancos grandes, cuidado com sobrecarga

### Otimização por Cenário

#### Alto Volume de Eventos (>1M eventos/dia)
```json
{
  "max_concurrent_days": 3,
  "pipeline_buffer_size": 200,
  "fetch_workers": 3,
  "process_workers": 8,
  "serialize_workers": 4,
  "write_workers": 2
}
```

#### Baixo Volume de Eventos (<100K eventos/dia)
```json
{
  "max_concurrent_days": 5,
  "pipeline_buffer_size": 50,
  "fetch_workers": 1,
  "process_workers": 2,
  "serialize_workers": 1,
  "write_workers": 1
}
```

#### Recursos Limitados
```json
{
  "enable_day_parallelism": false,
  "enable_pipeline": true,
  "process_workers": 2,
  "adaptive_scaling": true,
  "max_memory_usage_mb": 256
}
```

## 🚨 Troubleshooting

### Problemas Comuns

1. **Alto Uso de Memória**:
   - Reduza `pipeline_buffer_size`
   - Diminua `max_concurrent_days`
   - Ative `adaptive_scaling`

2. **Baixo Throughput**:
   - Aumente `process_workers`
   - Verifique gargalos no banco de dados
   - Aumente `pipeline_buffer_size`

3. **Muitos Erros de Conexão DB**:
   - Reduza `fetch_workers`
   - Diminua `max_concurrent_days`
   - Verifique limites do banco

### Logs de Debug

Para debug detalhado, configure:
```json
{
  "logging": {
    "level": "debug"
  }
}
```

## 📈 Benchmarks

### Performance Esperada

| Configuração | Eventos/seg | Melhoria vs Sequencial |
|-------------|-------------|------------------------|
| Sequencial  | 150         | -                      |
| 2 Workers   | 280         | 87%                    |
| 4 Workers   | 520         | 247%                   |
| 8 Workers   | 850         | 467%                   |
| Pipeline    | 1200        | 700%                   |

### Testes de Stress

Execute testes de performance:
```bash
go test -bench=BenchmarkParallelProcessing -benchtime=30s
```

## 🕐 Paralelismo para TODAY_ONLY_MODE

### Configuração Específica

O `today_only_mode` agora suporta paralelismo otimizado com configurações específicas:

```json
{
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
}
```

### Seleção Automática de Estratégia

| Volume de Eventos | Estratégia | Descrição |
|-------------------|------------|-----------|
| < 100 eventos | **Otimizado** | Processamento sequencial otimizado |
| 100-999 eventos | **Worker Pools** | Pools de workers para conversão |
| 1000+ eventos | **Pipeline** | Pipeline completo com stages paralelos |

### Configurações por Cenário

#### Desenvolvimento
```json
{
  "today_only_optimizations": {
    "enable_parallelism": false,
    "auto_select_strategy": false,
    "max_batch_size": 250,
    "optimized_workers": 1
  }
}
```

#### Produção Balanceada
```json
{
  "today_only_optimizations": {
    "enable_parallelism": true,
    "auto_select_strategy": true,
    "min_events_for_pipeline": 1000,
    "min_events_for_workers": 100,
    "max_batch_size": 500,
    "optimized_workers": 2
  }
}
```

#### Alto Volume
```json
{
  "today_only_optimizations": {
    "enable_parallelism": true,
    "auto_select_strategy": true,
    "min_events_for_pipeline": 500,
    "min_events_for_workers": 50,
    "max_batch_size": 1000,
    "optimized_workers": 4
  }
}
```

## 🔄 Migração

### Habilitando Paralelismo Gradualmente

1. **Fase 1**: Habilite apenas pipeline
```json
{
  "enable_pipeline": true,
  "enable_day_parallelism": false
}
```

2. **Fase 2**: Adicione paralelismo de dias
```json
{
  "enable_day_parallelism": true,
  "max_concurrent_days": 2
}
```

3. **Fase 3**: Ative controle adaptativo
```json
{
  "adaptive_scaling": true,
  "enable_resource_control": true
}
```

4. **Fase 4**: Otimize TODAY_ONLY_MODE
```json
{
  "today_only_optimizations": {
    "enable_parallelism": true,
    "auto_select_strategy": true
  }
}
```

### Rollback

Para voltar ao processamento sequencial:
```json
{
  "enable_pipeline": false,
  "enable_day_parallelism": false,
  "today_only_optimizations": {
    "enable_parallelism": false
  }
}
```

## 🎯 Próximos Passos

- Implementação de cache distribuído
- Suporte a múltiplos bancos de dados
- Integração com sistemas de monitoramento externos
- Auto-tuning baseado em machine learning
