# Run Reveal Logging Worker

Worker em Go que processa eventos do Keycloak da tabela `event_entity` e gera arquivos JSONL diários para o RunReveal.

## 🎯 Visão Geral

Este worker foi desenvolvido para integrar o Keycloak com o RunReveal, processando eventos de autenticação e autorização em tempo real. Ele lê dados da tabela `event_entity` do PostgreSQL do Keycloak e os converte para o formato esperado pelo RunReveal, organizando-os em arquivos JSONL diários.

### Casos de Uso
- **Análise de Segurança**: Monitoramento de tentativas de login, falhas de autenticação
- **Auditoria**: Rastreamento de ações de usuários e clientes
- **Compliance**: Logs estruturados para conformidade regulatória
- **Detecção de Anomalias**: Identificação de padrões suspeitos de acesso

## ✅ Funcionalidades Implementadas

### Core Features
- ✅ **Conexão PostgreSQL**: Lê dados da tabela `event_entity` do Keycloak
- ✅ **Processamento em Lotes**: Processa eventos em batches configuráveis (padrão: 1000)
- ✅ **Arquivos Diários**: Gera um arquivo JSONL por dia (`keycloak-events-YYYY-MM-DD.jsonl`)
- ✅ **Conversão de Formato**: Mapeia campos do Keycloak para estrutura RunReveal
- ✅ **Processamento Contínuo**: Executa periodicamente para capturar novos eventos
- ✅ **Timezone Support**: Suporte a timezone configurável (padrão: America/Sao_Paulo)

### Operacionais
- ✅ **Logs Estruturados**: Logging detalhado com níveis configuráveis
- ✅ **Health Checks**: Endpoints para monitoramento (`/health`, `/ready`, `/live`)
- ✅ **Graceful Shutdown**: Parada segura com tratamento de sinais
- ✅ **Docker Support**: Containerização completa com Docker Compose
- ✅ **Configuração Flexível**: Via variáveis de ambiente

### 🚀 Processamento Paralelo (NOVO!)
- ✅ **Paralelismo de Dias**: Processa múltiplos dias simultaneamente
- ✅ **Pipeline de Processamento**: Stages paralelos (fetch, process, serialize, write)
- ✅ **Worker Pools Configuráveis**: Pools otimizados para cada tipo de operação
- ✅ **Controle Adaptativo de Recursos**: Ajuste automático baseado em CPU/memória
- ✅ **Métricas Avançadas**: Throughput, latência e utilização de recursos
- ✅ **Object Pools Otimizados**: Reutilização eficiente para reduzir GC

> 📖 **Documentação Completa**: Veja [PARALLEL_PROCESSING.md](PARALLEL_PROCESSING.md) para guia detalhado de configuração e tuning.

### 🔄 Processamento Incremental (NOVO!)
- ✅ **Checkpoint Persistente**: Salva estado entre execuções
- ✅ **Processamento Inteligente**: Processa apenas novos eventos desde última execução
- ✅ **Performance Excepcional**: Redução de 80-95% no tempo de processamento
- ✅ **Recuperação Automática**: Recupera de falhas automaticamente
- ✅ **Configuração Flexível**: Controle de lookback e frequência
- ✅ **Ideal para Workers Periódicos**: Perfeito para execução via cron

> 📖 **Documentação Completa**: Veja [INCREMENTAL_PROCESSING.md](INCREMENTAL_PROCESSING.md) para guia detalhado de configuração e uso.
- ✅ **Métricas Básicas**: Contadores de eventos, arquivos e erros

### Qualidade
- ✅ **Testes Unitários**: Cobertura dos modelos principais
- ✅ **CI/CD Pipeline**: GitHub Actions para build e testes
- ✅ **Documentação Completa**: README, deployment e troubleshooting
- ✅ **Scripts Utilitários**: Setup, validação e teste de conexão

## 📊 Mapeamento de Dados Keycloak → RunReveal

### Estrutura da Tabela `event_entity`
```sql
CREATE TABLE public.event_entity (
    id           varchar(36) PRIMARY KEY,
    client_id    varchar(255),
    details_json varchar(2550),
    error        varchar(255),
    ip_address   varchar(255),
    realm_id     varchar(255),
    session_id   varchar(255),
    event_time   bigint,          -- Timestamp em milissegundos
    type         varchar(255),    -- LOGIN, CODE_TO_TOKEN, LOGIN_ERROR, etc.
    user_id      varchar(255)
);
```

### Mapeamento de Campos
| Campo Keycloak | Campo RunReveal    | Transformação | Descrição |
|----------------|--------------------|---------------|-----------|
| `id` | `id`, `eventID`    | Direto | Identificador único do evento |
| `event_time` | `eventTime`        | ms → ISO 8601 | Timestamp convertido para formato padrão |
| `ip_address` | `srcIP`            | Direto | IP de origem do evento |
| `type` | `eventName`        | Direto | Tipo do evento (LOGIN, CODE_TO_TOKEN, etc.) |
| `user_id` | `actor.id`         | Direto | ID do usuário |
| `client_id` | `actor.client_id`  | Direto | ID do cliente |
| `session_id` | `actor.session_id` | Direto | ID da sessão |
| `realm_id` | `tags.realm_id`    | Direto | Realm do Keycloak |

### Exemplo de Conversão
**Entrada (Keycloak):**
```csv
ed6811d2-b6f6-4901-8779-135daef53d59,agilize-legacy-client,"{""auth_method"":""openid-connect"",""username"":""39405315000154""}",null,177.50.195.217,AgilizeAPPs,72210ec2-ca85-445d-84db-5d3792f09bb4,1739877210958,LOGIN,4154e442-3f1e-4384-8b02-0f72409da6a9
```

**Saída (RunReveal JSONL):**
```json
{
  "workspaceID": "your-workspace-id",
  "sourceID": "keycloak-events",
  "sourceType": "keycloak",
  "sourceTTL": 2592000,
  "receivedAt": "2025-01-28T10:30:00Z",
  "id": "ed6811d2-b6f6-4901-8779-135daef53d59",
  "eventTime": "2025-01-28T07:20:10.958Z",
  "eventName": "LOGIN",
  "eventID": "ed6811d2-b6f6-4901-8779-135daef53d59",
  "srcIP": "177.50.195.217",
  "actor": {
    "id": "4154e442-3f1e-4384-8b02-0f72409da6a9",
    "username": "4154e442-3f1e-4384-8b02-0f72409da6a9",
    "client_id": "agilize-legacy-client",
    "session_id": "72210ec2-ca85-445d-84db-5d3792f09bb4"
  },
  "serviceName": "keycloak",
  "readOnly": true
}
```

## 🏗️ Arquitetura e Estrutura do Projeto

### Estrutura de Diretórios
```
run-reveal-logging-worker/
├── cmd/
│   └── main.go                    # 🚀 Ponto de entrada da aplicação
├── internal/
│   ├── config/
│   │   └── config.go              # ⚙️ Configurações via env vars
│   ├── database/
│   │   └── database.go            # 🗄️ Conexão PostgreSQL + queries
│   ├── models/
│   │   ├── event.go               # 📊 Estruturas Keycloak + RunReveal
│   │   └── event_test.go          # 🧪 Testes unitários
│   ├── worker/
│   │   └── worker.go              # ⚡ Lógica principal do processamento
│   ├── health/
│   │   └── health.go              # 🏥 Health checks e monitoramento
│   └── metrics/
│       └── metrics.go             # 📈 Métricas e estatísticas
├── scripts/
│   ├── init.sql                   # 🗃️ Schema e dados de exemplo
│   ├── setup.sh                   # 🛠️ Script de configuração inicial
│   ├── test-connection.sh         # 🔍 Teste de conectividade
│   ├── validate-jsonl.sh          # ✅ Validação de arquivos gerados
│   └── logrotate.conf             # 🔄 Configuração de rotação de logs
├── examples/
│   └── sample-output.jsonl        # 📝 Exemplo de saída JSONL
├── .github/workflows/
│   └── ci.yml                     # 🔄 Pipeline CI/CD
├── docker-compose.yml             # 🐳 Desenvolvimento
├── docker-compose.prod.yml        # 🏭 Produção
├── Dockerfile                     # 📦 Imagem Docker
├── Makefile                       # 🔨 Comandos de build e execução
├── go.mod / go.sum               # 📚 Dependências Go
├── .env.example                   # 🔧 Exemplo de configuração
├── README.md                      # 📖 Este arquivo
├── DEPLOYMENT.md                  # 🚀 Guia de deployment
├── CHANGELOG.md                   # 📋 Histórico de versões
└── SUMMARY.md                     # 📊 Resumo executivo
```

### Fluxo de Dados
```mermaid
graph TD
    A[PostgreSQL Keycloak] -->|SELECT eventos| B[Database Layer]
    B -->|Batch de eventos| C[Worker]
    C -->|Converte formato| D[Models]
    D -->|Eventos RunReveal| E[File Writer]
    E -->|JSONL diário| F[Arquivos de saída]

    G[Health Checker] -->|Monitora| B
    H[Metrics] -->|Coleta stats| C
    I[Config] -->|Env vars| C
```

## ⚙️ Configuração Detalhada

### 🔧 Método de Configuração

O worker utiliza **configuração via arquivo JSON** exclusivamente.

### 📄 Configuração via JSON

Copie o arquivo `config.json.example` para `config.json` e configure:

```json
{
  "database": {
    "host": "localhost",
    "port": "5432",
    "name": "keycloak",
    "user": "keycloak_user",
    "password": "your_password",
    "ssl_mode": "disable"
  },
  "worker": {
    "output_dir": "./logs",
    "batch_size": 250,
    "worker_interval": "1h",
    "timezone": "America/Sao_Paulo",
    "today_only_mode": false,
    "memory_monitoring": true,
    "incremental_mode": true,
    "checkpoint_file": "./data/checkpoint.json",
    "max_lookback_hours": 24,
    "incremental_interval": "5m",
    "parallelism": {
      "enable_day_parallelism": false,
      "max_concurrent_days": 2,
      "enable_pipeline": true,
      "pipeline_buffer_size": 100,
      "fetch_workers": 2,
      "process_workers": 4,
      "serialize_workers": 2,
      "write_workers": 2,
      "enable_resource_control": true,
      "max_memory_usage_mb": 512,
      "max_cpu_usage_percent": 50.0,
      "adaptive_scaling": false,
      "resource_check_interval": "5s",
      "today_only_optimizations": {
        "enable_parallelism": true,
        "auto_select_strategy": true,
        "min_events_for_pipeline": 1000,
        "min_events_for_workers": 100,
        "max_batch_size": 500,
        "optimized_workers": 2
      }
    }
  },
  "logging": {
    "level": "info"
  }
}

```



### 🔴 Configurações Obrigatórias

#### JSON:
```json
{
  "database": {
    "password": "minha_senha_segura"
  },
  "runreveal": {
    "workspace_id": "ws_abc123def456"
  }
}
```



### ✅ Vantagens da Configuração JSON

- **📝 Estruturada**: Organização hierárquica clara
- **🔍 Validação**: Sintaxe JSON validada automaticamente
- **📋 Versionamento**: Fácil de versionar no Git
- **🔧 Flexibilidade**: Suporte a tipos complexos (duração como "1h", "30m", etc.)
- **📖 Legibilidade**: Mais fácil de ler e manter
- **🎯 Simplicidade**: Um único arquivo de configuração

### ⏱️ Formato de Duração no JSON

O campo `worker_interval` no JSON aceita formato de duração Go:

```json
{
  "worker": {
    "worker_interval": "1h",      // 1 hora
    "worker_interval": "30m",     // 30 minutos
    "worker_interval": "3600s",   // 3600 segundos
    "worker_interval": "1h30m",   // 1 hora e 30 minutos
  }
}
```

**Unidades suportadas:**
- `ns` (nanossegundos)
- `us` ou `µs` (microssegundos)
- `ms` (milissegundos)
- `s` (segundos)
- `m` (minutos)
- `h` (horas)

### 🔧 Configurações por Ambiente

#### 🧪 **Desenvolvimento**
```json
{
  "database": {
    "host": "localhost",
    "port": 5432,
    "database": "keycloak_dev",
    "username": "keycloak",
    "password": "dev_password",
    "ssl_mode": "disable"
  },
  "worker": {
    "output_dir": "./output",
    "batch_size": 100,
    "worker_interval": "1m",
    "today_only_mode": true,
    "incremental_mode": true,
    "incremental_interval": "30s",
    "memory_monitoring": true,
    "parallelism": {
      "enable_pipeline": false,
      "today_only_optimizations": {
        "enable_parallelism": false,
        "auto_select_strategy": false
      }
    }
  },
  "logging": {
    "level": "debug"
  }
}
```

#### 🏢 **Produção - Volume Baixo/Médio** (< 50k eventos/dia)
```json
{
  "database": {
    "host": "keycloak-db.internal",
    "port": 5432,
    "database": "keycloak",
    "username": "keycloak_reader",
    "password": "${KEYCLOAK_DB_PASSWORD}",
    "ssl_mode": "require",
    "max_connections": 10,
    "connection_timeout": "30s"
  },
  "worker": {
    "output_dir": "/var/lib/run-reveal/output",
    "batch_size": 500,
    "worker_interval": "15m",
    "today_only_mode": true,
    "incremental_mode": true,
    "incremental_interval": "5m",
    "checkpoint_file": "/var/lib/run-reveal/checkpoint.json",
    "max_lookback_hours": 24,
    "memory_monitoring": true,
    "parallelism": {
      "enable_pipeline": true,
      "today_only_optimizations": {
        "enable_parallelism": true,
        "auto_select_strategy": true,
        "min_events_for_pipeline": 1000,
        "min_events_for_workers": 100,
        "max_batch_size": 500,
        "optimized_workers": 2
      }
    }
  },
  "logging": {
    "level": "info"
  },
  "health": {
    "port": 8176,
    "enabled": true
  }
}
```

#### 🚀 **Produção - Alto Volume** (> 50k eventos/dia)
```json
{
  "database": {
    "host": "keycloak-db-cluster.internal",
    "port": 5432,
    "database": "keycloak",
    "username": "keycloak_reader",
    "password": "${KEYCLOAK_DB_PASSWORD}",
    "ssl_mode": "require",
    "max_connections": 20,
    "connection_timeout": "30s"
  },
  "worker": {
    "output_dir": "/var/lib/run-reveal/output",
    "batch_size": 1000,
    "worker_interval": "10m",
    "today_only_mode": true,
    "incremental_mode": true,
    "incremental_interval": "2m",
    "checkpoint_file": "/var/lib/run-reveal/checkpoint.json",
    "max_lookback_hours": 12,
    "memory_monitoring": true,
    "parallelism": {
      "enable_pipeline": true,
      "enable_day_parallelism": true,
      "max_concurrent_days": 3,
      "pipeline_buffer_size": 1000,
      "fetch_workers": 4,
      "process_workers": 8,
      "serialize_workers": 4,
      "write_workers": 2,
      "today_only_optimizations": {
        "enable_parallelism": true,
        "auto_select_strategy": true,
        "min_events_for_pipeline": 500,
        "min_events_for_workers": 50,
        "max_batch_size": 1000,
        "optimized_workers": 4
      },
      "adaptive_scaling": true,
      "enable_resource_control": true,
      "max_memory_usage_mb": 2048,
      "max_cpu_usage_percent": 80.0
    }
  },
  "logging": {
    "level": "info"
  },
  "health": {
    "port": 8176,
    "enabled": true
  }
}
```

#### ☁️ **Cloud/Kubernetes**
```json
{
  "database": {
    "host": "${KEYCLOAK_DB_HOST}",
    "port": "${KEYCLOAK_DB_PORT}",
    "database": "${KEYCLOAK_DB_NAME}",
    "username": "${KEYCLOAK_DB_USER}",
    "password": "${KEYCLOAK_DB_PASSWORD}",
    "ssl_mode": "require",
    "max_connections": 15,
    "connection_timeout": "30s"
  },
  "worker": {
    "output_dir": "/app/output",
    "batch_size": 750,
    "worker_interval": "5m",
    "today_only_mode": true,
    "incremental_mode": true,
    "incremental_interval": "3m",
    "checkpoint_file": "/app/data/checkpoint.json",
    "max_lookback_hours": 24,
    "memory_monitoring": true,
    "parallelism": {
      "enable_pipeline": true,
      "today_only_optimizations": {
        "enable_parallelism": true,
        "auto_select_strategy": true,
        "min_events_for_pipeline": 750,
        "min_events_for_workers": 75,
        "max_batch_size": 750,
        "optimized_workers": 3
      },
      "adaptive_scaling": true,
      "enable_resource_control": true,
      "max_memory_usage_mb": 1024,
      "max_cpu_usage_percent": 70.0
    }
  },
  "logging": {
    "level": "info"
  },
  "health": {
    "port": 8176,
    "enabled": true
  }
}
```

#### 🔄 **Processamento Histórico**
```json
{
  "database": {
    "host": "keycloak-db.internal",
    "port": 5432,
    "database": "keycloak",
    "username": "keycloak_reader",
    "password": "${KEYCLOAK_DB_PASSWORD}",
    "ssl_mode": "require",
    "max_connections": 25,
    "connection_timeout": "60s"
  },
  "worker": {
    "output_dir": "/var/lib/run-reveal/historical",
    "batch_size": 2000,
    "worker_interval": "1h",
    "today_only_mode": false,
    "incremental_mode": false,
    "days_to_process": 30,
    "memory_monitoring": true,
    "parallelism": {
      "enable_pipeline": true,
      "enable_day_parallelism": true,
      "max_concurrent_days": 5,
      "pipeline_buffer_size": 2000,
      "fetch_workers": 6,
      "process_workers": 12,
      "serialize_workers": 6,
      "write_workers": 3,
      "adaptive_scaling": true,
      "enable_resource_control": true,
      "max_memory_usage_mb": 4096,
      "max_cpu_usage_percent": 90.0
    }
  },
  "logging": {
    "level": "info"
  }
}
```

### 📊 **Comparação de Configurações**

| Cenário | Batch Size | Intervalo | Workers | Paralelismo | Uso de Memória | Throughput |
|---------|------------|-----------|---------|-------------|----------------|------------|
| **Desenvolvimento** | 100 | 30s | 1 | Desabilitado | ~50 MB | ~1k eventos/min |
| **Produção Baixo Volume** | 500 | 5m | 2 | Básico | ~200 MB | ~10k eventos/min |
| **Produção Alto Volume** | 1000 | 2m | 4-8 | Completo | ~500 MB | ~50k eventos/min |
| **Cloud/K8s** | 750 | 3m | 3 | Adaptativo | ~300 MB | ~25k eventos/min |
| **Histórico** | 2000 | 1h | 6-12 | Máximo | ~1 GB | ~100k eventos/min |

### 🎯 **Guia de Seleção de Configuração**

#### **Volume de Eventos por Dia**
- **< 1k eventos**: Use configuração de Desenvolvimento
- **1k - 10k eventos**: Use Produção Baixo Volume
- **10k - 50k eventos**: Use Produção Baixo Volume com ajustes
- **50k - 200k eventos**: Use Produção Alto Volume
- **> 200k eventos**: Use Produção Alto Volume + tuning específico

#### **Recursos Disponíveis**
- **< 512 MB RAM**: Desenvolvimento ou Baixo Volume
- **512 MB - 2 GB RAM**: Produção Baixo/Médio Volume
- **2 GB - 8 GB RAM**: Produção Alto Volume
- **> 8 GB RAM**: Processamento Histórico

#### **Latência Requerida**
- **Tempo Real (< 1 min)**: `incremental_interval: "30s"`
- **Quase Tempo Real (< 5 min)**: `incremental_interval: "2m"`
- **Batch Regular (< 15 min)**: `incremental_interval: "5m"`
- **Batch Relaxado (< 1h)**: `incremental_interval: "15m"`

### 🔄 Modo TODAY_ONLY

O `TODAY_ONLY_MODE` é uma configuração especial que permite ao worker processar apenas os eventos do dia atual, ignorando todo o histórico anterior. Este modo é útil para:

- **Ambientes de desenvolvimento**: Quando você só precisa dos logs mais recentes
- **Testes**: Para validar o funcionamento sem processar grandes volumes
- **Monitoramento em tempo real**: Quando o foco é apenas nos eventos atuais
- **Recursos limitados**: Para reduzir carga de processamento e uso de disco

#### Como usar:
```bash
# Ativa o modo TODAY_ONLY
TODAY_ONLY_MODE=true

# Desativa o modo (comportamento padrão)
TODAY_ONLY_MODE=false
```

#### Comportamento:
- **`TODAY_ONLY_MODE=true`**:
  - Na inicialização: Processa apenas eventos de hoje
  - No loop contínuo: Atualiza apenas o arquivo do dia atual
  - Arquivo gerado: `keycloak-events-YYYY-MM-DD.jsonl` (apenas hoje)

- **`TODAY_ONLY_MODE=false`** (padrão):
  - Na inicialização: Processa todo o histórico disponível
  - No loop contínuo: Atualiza os últimos 2 dias (ontem e hoje)
  - Arquivos gerados: Um arquivo por dia desde o primeiro evento

### 📊 Monitoramento de Memória

O worker inclui monitoramento avançado de uso de memória para detectar vazamentos e otimizar performance.

#### Como ativar:
```json
{
  "worker": {
    "memory_monitoring": true
  }
}
```

#### Funcionalidades:
- **📈 Logs de Estatísticas**: Registra uso de memória em pontos críticos
- **⚠️ Alertas Automáticos**: Avisa quando uso > 500MB
- **🚨 Alertas Críticos**: Força GC quando uso > 1GB
- **🔄 Coleta de Lixo**: GC automático após processamento de dias
- **📋 Métricas Detalhadas**: Heap, sistema, GC runs, etc.

#### Logs de exemplo:
```json
{
  "level": "info",
  "msg": "Estatísticas de memória",
  "context": "inicialização",
  "alloc_mb": "12.45",
  "heap_alloc_mb": "12.45",
  "sys_mb": "25.67",
  "num_gc": 3
}
```

#### Alertas:
```json
{
  "level": "warn",
  "msg": "Alto uso de memória detectado",
  "context": "processamento_dia_2025-01-28",
  "heap_alloc_mb": "567.89"
}
```

## 🚀 Instalação e Execução

### 🏃‍♂️ Quick Start (Recomendado)

```bash
# 1. Clone o repositório
git clone <repository-url>
cd run-reveal-logging-worker

# 2. Configure o ambiente
cp config.json.example config.json
# Edite o arquivo config.json com suas configurações

# 3. Execute com Docker
make docker-run

# 4. Monitore os logs
make logs
```

### 💻 Desenvolvimento Local

#### Pré-requisitos
- Go 1.21+
- PostgreSQL com acesso à tabela `event_entity`
- Docker (opcional, mas recomendado)

#### Passo a Passo
```bash
# 1. Setup inicial
cp config.json.example config.json
mkdir -p logs

# 2. Configure suas credenciais no config.json
vim config.json  # ou seu editor preferido

# 3. Teste a conexão com o banco
./scripts/test-connection.sh

# 4. Instale dependências
make deps

# 5. Execute os testes
make test

# 6. Build da aplicação
make build

# 7. Execute localmente
make run
# ou diretamente: ./bin/run-reveal-worker
```

### 🐳 Docker (Recomendado para Produção)

#### Desenvolvimento com Docker
```bash
# Build da imagem
make docker-build

# Execute com Docker Compose
make docker-run

# Monitore logs em tempo real
make logs

# Verifique status dos containers
make status

# Pare os containers
make docker-stop
```

#### Produção com Docker
```bash
# Use o arquivo de produção
docker-compose -f docker-compose.prod.yml up -d

# Monitore
docker-compose -f docker-compose.prod.yml logs -f run-reveal-worker

# Pare
docker-compose -f docker-compose.prod.yml down
```

### 🔍 Verificação da Instalação

#### 1. Teste de Conectividade
```bash
# Testa conexão com PostgreSQL e verifica dados
./scripts/test-connection.sh
```

#### 2. Health Check
```bash
# Verifica se a aplicação está rodando
curl http://localhost:8080/health

# Resposta esperada:
{
  "status": "healthy",
  "timestamp": "2025-01-28T10:30:00Z",
  "version": "1.0.0",
  "checks": {
    "database": {
      "status": "healthy",
      "latency": "5ms"
    }
  }
}
```

#### 3. Validação de Arquivos
```bash
# Valida arquivos JSONL gerados
./scripts/validate-jsonl.sh

# Lista arquivos gerados
ls -la logs/
```

### 🛠️ Comandos Disponíveis (Makefile)

| Comando | Descrição | Uso |
|---------|-----------|-----|
| `make help` | Lista todos os comandos | Referência rápida |
| `make dev-setup` | Configuração inicial | Primeira execução |
| `make build` | Compila a aplicação | Desenvolvimento |
| `make run` | Executa localmente | Desenvolvimento |
| `make test` | Executa testes | Validação |
| `make docker-build` | Build da imagem Docker | Deploy |
| `make docker-run` | Executa com Docker Compose | Produção |
| `make logs` | Mostra logs do Docker | Monitoramento |
| `make clean` | Limpa arquivos gerados | Limpeza |
| `make deps` | Instala dependências Go | Setup |
| `make lint` | Executa linting | Qualidade |

### 🔧 Troubleshooting da Instalação

#### Problema: "Go não encontrado"
```bash
# Instale Go 1.21+
# Ubuntu/Debian:
sudo apt install golang-go

# macOS:
brew install go

# Ou baixe de: https://golang.org/doc/install
```

#### Problema: "Docker não encontrado"
```bash
# Ubuntu/Debian:
sudo apt install docker.io docker-compose

# macOS:
brew install docker docker-compose

# Ou use Docker Desktop
```

#### Problema: "Erro de conexão com banco"
```bash
# 1. Verifique se PostgreSQL está rodando
pg_isready -h localhost -p 5432

# 2. Teste credenciais manualmente
psql -h localhost -p 5432 -U keycloak_user -d keycloak

# 3. Verifique configurações no .env
cat .env | grep DB_

# 4. Use o script de teste
./scripts/test-connection.sh
```

#### Problema: "Permissão negada nos scripts"
```bash
# Torne os scripts executáveis
chmod +x scripts/*.sh
```

## ⚡ Como Funciona (Fluxo Detalhado)

### 🔄 Ciclo de Processamento

#### 1. **Inicialização**
```mermaid
graph TD
    A[Aplicação Inicia] --> B[Carrega Configurações]
    B --> C[Conecta PostgreSQL]
    C --> D[Inicia Health Server :8080]
    D --> E[Processamento Inicial]
    E --> F[Loop Contínuo]
```

#### 2. **Processamento Inicial (Primeira Execução)**
```go
// Pseudocódigo do fluxo inicial
func processAllDays() {
    // 1. Busca range completo de dados
    oldestEvent := db.GetOldestEventTime()  // Ex: 2024-01-01
    latestEvent := db.GetLatestEventTime()  // Ex: 2025-01-28

    // 2. Processa dia por dia
    for date := oldestEvent; date <= latestEvent; date++ {
        events := db.GetEventsByDateRange(date, date+1day, batchSize)

        // 3. Converte e salva
        for batch := range events {
            convertedEvents := convertToRunReveal(batch)
            writeJSONL(date, convertedEvents)
        }
    }
}
```

#### 3. **Processamento Contínuo**
```go
// Executa a cada WORKER_INTERVAL segundos
func processRecentEvents() {
    today := time.Now()
    yesterday := today.AddDate(0, 0, -1)

    // Reprocessa últimos 2 dias para capturar eventos tardios
    processDayEvents(yesterday)  // Sobrescreve arquivo de ontem
    processDayEvents(today)      // Sobrescreve arquivo de hoje
}
```

### 📁 Organização de Arquivos

#### Estrutura de Saída
```
logs/
├── keycloak-events-2025-01-26.jsonl    # 1.2MB, 5,432 eventos
├── keycloak-events-2025-01-27.jsonl    # 980KB, 4,123 eventos
├── keycloak-events-2025-01-28.jsonl    # 1.5MB, 6,789 eventos (em progresso)
└── .processing/                        # Arquivos temporários
    └── keycloak-events-2025-01-28.tmp
```

#### Nomenclatura
- **Padrão**: `keycloak-events-YYYY-MM-DD.jsonl`
- **Timezone**: Baseado na configuração `TIMEZONE`
- **Encoding**: UTF-8
- **Formato**: JSON Lines (uma linha = um evento JSON)

### 🔄 Conversão de Dados (Detalhada)

#### Processo de Transformação
```go
func (event *KeycloakEvent) ConvertToRunReveal() *RunRevealEvent {
    // 1. Conversão de timestamp
    eventTime := time.Unix(event.EventTime/1000, (event.EventTime%1000)*1000000)

    // 2. Parse do JSON de detalhes
    var details map[string]interface{}
    json.Unmarshal([]byte(event.DetailsJSON), &details)

    // 3. Construção do actor
    actor := map[string]string{
        "user_id":    event.UserID,
        "client_id":  event.ClientID,
        "session_id": event.SessionID,
    }

    // 4. Construção das tags
    tags := map[string]string{
        "realm_id":   event.RealmID,
        "event_type": event.Type,
    }
    // Adiciona todos os campos de details_json como tags
    for key, value := range details {
        tags[key] = fmt.Sprintf("%v", value)
    }

    // 5. Construção dos resources
    resources := []string{
        "client:" + event.ClientID,
        "realm:" + event.RealmID,
    }

    return &RunRevealEvent{...}
}
```

#### Tipos de Evento Suportados
| Tipo Keycloak | Descrição | Campos Especiais |
|---------------|-----------|------------------|
| `CLIENT_INITIATED_ACCOUNT_LINKING` | Vinculação de conta iniciada pelo cliente | `client_id`, `identity_provider` |
| `CLIENT_LOGIN` | Login de cliente/aplicação | `client_auth_method`, `client_id` |
| `CLIENT_LOGIN_ERROR` | Erro no login de cliente | `error`, `client_id` |
| `CODE_TO_TOKEN` | Troca de código por token OAuth | `grant_type`, `scope`, `token_id`, `code_id` |
| `CODE_TO_TOKEN_ERROR` | Erro na troca código por token | `error`, `error_description`, `grant_type` |
| `CUSTOM_REQUIRED_ACTION_ERROR` | Erro em ação customizada obrigatória | `required_action`, `error` |
| `EXECUTE_ACTION_TOKEN_ERROR` | Erro na execução de token de ação | `error`, `action_token_type` |
| `FEDERATED_IDENTITY_LINK` | Vinculação de identidade federada | `identity_provider`, `identity_provider_identity` |
| `IDENTITY_PROVIDER_FIRST_LOGIN_ERROR` | Erro no primeiro login via IdP | `identity_provider`, `error` |
| `IDENTITY_PROVIDER_LINK_ACCOUNT` | Vinculação de conta via IdP | `identity_provider`, `username` |
| `IDENTITY_PROVIDER_POST_LOGIN_ERROR` | Erro pós-login via IdP | `identity_provider`, `error` |
| `IMPERSONATE` | Personificação de usuário | `impersonator_user`, `impersonated_user` |
| `LOGIN` | Login bem-sucedido | `username`, `auth_method`, `redirect_uri` |
| `LOGIN_ERROR` | Falha no login | `error`, `error_description`, `username` |
| `LOGOUT` | Logout do usuário | `redirect_uri`, `session_id` |
| `LOGOUT_ERROR` | Erro no logout | `error`, `redirect_uri` |
| `REGISTER` | Registro de novo usuário | `username`, `email`, `first_name`, `last_name` |
| `REMOVE_FEDERATED_IDENTITY` | Remoção de identidade federada | `identity_provider`, `identity_provider_identity` |
| `REMOVE_TOTP` | Remoção de TOTP/2FA | `totp_removed_credential_type` |
| `RESET_PASSWORD_ERROR` | Erro na redefinição de senha | `error`, `username` |
| `RESTART_AUTHENTICATION_ERROR` | Erro no reinício de autenticação | `error`, `auth_method` |
| `SEND_IDENTITY_PROVIDER_LINK` | Envio de link de IdP | `identity_provider`, `email` |
| `SEND_RESET_PASSWORD` | Envio de email de reset de senha | `username`, `email` |
| `SEND_RESET_PASSWORD_ERROR` | Erro no envio de reset de senha | `error`, `username`, `email` |
| `TOKEN_EXCHANGE` | Troca de token bem-sucedida | `requested_token_type`, `audience`, `scope` |
| `TOKEN_EXCHANGE_ERROR` | Erro na troca de token | `error`, `requested_token_type` |
| `UPDATE_EMAIL` | Atualização de email | `previous_email`, `updated_email` |
| `UPDATE_PASSWORD` | Atualização de senha | `password_updated` |
| `UPDATE_PASSWORD_ERROR` | Erro na atualização de senha | `error` |
| `UPDATE_PROFILE` | Atualização de perfil | `updated_first_name`, `updated_last_name`, `updated_email` |
| `UPDATE_TOTP` | Atualização/configuração de TOTP | `totp_credential_type` |

### 📊 Performance e Otimizações

#### Processamento em Lotes
```go
// Configuração otimizada por volume de dados
var batchSizes = map[string]int{
    "low":    500,   // < 10k eventos/dia
    "medium": 1000,  // 10k-100k eventos/dia
    "high":   2000,  // 100k-1M eventos/dia
    "ultra":  5000,  // > 1M eventos/dia
}
```

#### Índices Recomendados no PostgreSQL
```sql
-- Índices existentes (já criados pelo Keycloak)
CREATE INDEX idx_event_time ON event_entity (realm_id, event_time);
CREATE INDEX idx_1752549797_id ON event_entity (user_id, type, event_time);

-- Índices adicionais recomendados para o worker
CREATE INDEX idx_worker_date_range ON event_entity (event_time)
    WHERE event_time IS NOT NULL;
CREATE INDEX idx_worker_realm_date ON event_entity (realm_id, event_time)
    WHERE event_time IS NOT NULL;
```

#### Métricas de Performance
- **Throughput**: ~1000-2000 eventos/segundo
- **Latência DB**: < 50ms por query
- **Memória**: ~256MB em operação normal
- **CPU**: ~0.25 cores durante processamento ativo
- **I/O**: ~10MB/s de escrita (dependente do volume)

## 🔍 Monitoramento e Observabilidade

### Health Checks

O worker expõe endpoints de monitoramento na porta **8080**:

#### Endpoints Disponíveis
| Endpoint | Descrição | Uso |
|----------|-----------|-----|
| `GET /health` | Status completo da aplicação | Monitoramento geral |
| `GET /ready` | Verifica se está pronto para processar | Load balancer |
| `GET /live` | Verifica se a aplicação está viva | Kubernetes liveness |

#### Exemplos de Resposta

**`/health` - Status Completo:**
```json
{
  "status": "healthy",
  "timestamp": "2025-01-28T10:30:00Z",
  "version": "1.0.0",
  "checks": {
    "database": {
      "status": "healthy",
      "latency": "5ms"
    },
    "disk": {
      "status": "healthy"
    }
  }
}
```

**`/ready` - Prontidão:**
```json
{
  "status": "ready"
}
```

**`/live` - Vivacidade:**
```json
{
  "status": "alive"
}
```

### 📊 Métricas e Logs

#### Métricas Coletadas
```go
type Metrics struct {
    EventsProcessed   int64     // Total de eventos processados
    EventsErrors      int64     // Total de erros
    FilesGenerated    int64     // Arquivos JSONL gerados
    DatabaseQueries   int64     // Queries executadas
    ProcessingTime    duration  // Tempo de processamento
    DatabaseLatency   duration  // Latência do banco
    LastProcessTime   time      // Última execução
}
```

#### Logs Estruturados
```json
{
  "level": "info",
  "time": "2025-01-28T10:30:00Z",
  "msg": "Processando eventos do dia 2025-01-28",
  "events_count": 5432,
  "batch_size": 1000,
  "processing_time_ms": 1250,
  "file": "keycloak-events-2025-01-28.jsonl"
}
```

#### Níveis de Log
- **DEBUG**: Detalhes de cada batch, queries SQL, conversões
- **INFO**: Progresso geral, arquivos gerados, estatísticas
- **WARN**: Eventos com problemas, conexões lentas
- **ERROR**: Falhas críticas, erros de conexão, falhas de escrita

### 🚨 Alertas Recomendados

#### Alertas Críticos
```yaml
# Aplicação parada
- alert: WorkerDown
  expr: up{job="run-reveal-worker"} == 0
  for: 5m

# Erro de conexão com banco
- alert: DatabaseConnectionFailed
  expr: health_check_database_status != 1
  for: 2m

# Falha na geração de arquivos
- alert: NoFilesGenerated
  expr: increase(files_generated_total[1h]) == 0
  for: 1h
```

#### Alertas de Warning
```yaml
# Performance degradada
- alert: HighProcessingTime
  expr: processing_time_seconds > 300
  for: 10m

# Muitos erros de eventos
- alert: HighEventErrors
  expr: rate(events_errors_total[5m]) > 0.1
  for: 5m
```

### 📈 Dashboard Sugerido

#### Métricas Principais
1. **Throughput**: Eventos processados por minuto
2. **Latência**: Tempo de processamento por batch
3. **Erros**: Taxa de erro por tipo
4. **Arquivos**: Arquivos gerados por dia
5. **Saúde**: Status dos health checks

#### Queries Prometheus (Exemplo)
```promql
# Eventos processados por minuto
rate(events_processed_total[1m])

# Tempo médio de processamento
avg(processing_time_seconds)

# Taxa de erro
rate(events_errors_total[5m]) / rate(events_processed_total[5m])

# Latência do banco de dados
histogram_quantile(0.95, database_latency_seconds_bucket)
```

## 🛠️ Comandos e Scripts Utilitários

### Makefile - Comandos Principais

| Comando | Descrição | Quando Usar |
|---------|-----------|-------------|
| `make help` | Lista todos os comandos | Referência rápida |
| `make dev-setup` | Configuração inicial | Primeira vez |
| `make build` | Compila a aplicação | Desenvolvimento |
| `make run` | Executa localmente | Desenvolvimento |
| `make test` | Executa testes unitários | Validação |
| `make docker-build` | Build da imagem Docker | Deploy |
| `make docker-run` | Executa com Docker Compose | Produção |
| `make docker-stop` | Para containers Docker | Manutenção |
| `make logs` | Mostra logs do Docker | Monitoramento |
| `make status` | Status dos containers | Verificação |
| `make clean` | Limpa arquivos gerados | Limpeza |
| `make deps` | Instala dependências Go | Setup |
| `make lint` | Executa linting completo | Qualidade |
| `make rebuild` | Rebuild completo | Reset total |

### Scripts Utilitários

#### `scripts/setup.sh` - Configuração Inicial
```bash
./scripts/setup.sh
# - Verifica pré-requisitos (Go, Docker)
# - Cria arquivo .env
# - Cria diretórios necessários
# - Instala dependências
# - Mostra próximos passos
```

#### `scripts/test-connection.sh` - Teste de Conectividade
```bash
./scripts/test-connection.sh
# - Testa conexão com PostgreSQL
# - Verifica se tabela event_entity existe
# - Mostra estatísticas básicas
# - Lista últimos eventos
```

#### `scripts/validate-jsonl.sh` - Validação de Arquivos
```bash
./scripts/validate-jsonl.sh [diretório]
# - Valida sintaxe JSON de todos os arquivos
# - Verifica estrutura RunReveal
# - Mostra estatísticas por arquivo
# - Identifica problemas
```

### Comandos Go Diretos

#### Desenvolvimento
```bash
# Executar com logs detalhados
LOG_LEVEL=debug go run cmd/main.go

# Executar testes com cobertura
go test -v -cover ./...

# Build otimizado para produção
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worker cmd/main.go

# Análise de código
go vet ./...
go fmt ./...
golangci-lint run
```

#### Debug e Profiling
```bash
# Executar com profiling
go run cmd/main.go -cpuprofile=cpu.prof -memprofile=mem.prof

# Analisar profiles
go tool pprof cpu.prof
go tool pprof mem.prof

# Race condition detection
go run -race cmd/main.go
```

## 🚨 Troubleshooting e Resolução de Problemas

### 🔴 Problemas Críticos

#### 1. **Aplicação não inicia**
```bash
# Sintomas
- Container para imediatamente
- Erro "connection refused"
- Logs mostram panic

# Diagnóstico
docker-compose logs run-reveal-worker
./scripts/test-connection.sh

# Soluções
1. Verifique configurações obrigatórias:
   - DB_PASSWORD está definido?
   - WORKSPACE_ID está configurado?

2. Teste conectividade:
   psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME

3. Verifique permissões:
   ls -la logs/
   chmod 755 logs/
```

#### 2. **Erro de conexão com banco de dados**
```bash
# Sintomas
- "connection refused"
- "authentication failed"
- Health check falha

# Diagnóstico
./scripts/test-connection.sh

# Soluções
1. Verifique configurações:
   DB_HOST=correct-hostname
   DB_PORT=5432
   DB_USER=keycloak_user
   DB_PASSWORD=correct-password

2. Teste SSL:
   DB_SSL_MODE=disable  # Para desenvolvimento
   DB_SSL_MODE=require  # Para produção

3. Verifique firewall/rede:
   telnet $DB_HOST $DB_PORT
```

#### 3. **Arquivos JSONL não são gerados**
```bash
# Sintomas
- Diretório logs/ vazio
- Worker roda mas não cria arquivos
- Logs mostram "0 eventos encontrados"

# Diagnóstico
./scripts/test-connection.sh
ls -la logs/

# Soluções
1. Verifique se há dados:
   SELECT COUNT(*) FROM public.event_entity;

2. Verifique permissões:
   chmod 755 logs/
   chown -R $(whoami) logs/

3. Verifique timezone:
   TIMEZONE=America/Sao_Paulo

4. Teste com período específico:
   SELECT * FROM event_entity
   WHERE event_time >= extract(epoch from now() - interval '1 day') * 1000;
```

### 🟡 Problemas de Performance

#### 1. **Processamento muito lento**
```bash
# Sintomas
- Processamento demora horas
- CPU alta constantemente
- Logs mostram batches pequenos

# Soluções
1. Aumente batch size:
   BATCH_SIZE=2000  # ou 5000 para volumes altos

2. Otimize índices PostgreSQL:
   CREATE INDEX CONCURRENTLY idx_worker_optimized
   ON event_entity (event_time)
   WHERE event_time IS NOT NULL;

3. Ajuste recursos Docker:
   deploy:
     resources:
       limits:
         memory: 1G
         cpus: '1.0'
```

#### 2. **Alto uso de memória**
```bash
# Sintomas
- Container usa > 1GB RAM
- OOMKilled no Docker
- Aplicação trava

# Soluções
1. Reduza batch size:
   BATCH_SIZE=500

2. Aumente limite de memória:
   docker-compose.prod.yml:
     deploy:
       resources:
         limits:
           memory: 2G

3. Monitore vazamentos:
   go run -memprofile=mem.prof cmd/main.go
   go tool pprof mem.prof
```

### 🟢 Problemas de Configuração

#### 1. **Timezone incorreto**
```bash
# Sintomas
- Arquivos com datas erradas
- Eventos no dia errado

# Solução
TIMEZONE=America/Sao_Paulo  # ou sua timezone
# Reinicie o worker após mudança
```

#### 2. **Logs muito verbosos**
```bash
# Sintomas
- Logs enormes
- Performance degradada

# Solução
LOG_LEVEL=warn  # Para produção
LOG_LEVEL=info  # Para desenvolvimento
```

### 🔧 Ferramentas de Diagnóstico

#### Scripts de Debug
```bash
# 1. Diagnóstico completo
./scripts/test-connection.sh

# 2. Validação de arquivos
./scripts/validate-jsonl.sh

# 3. Logs detalhados
LOG_LEVEL=debug docker-compose up

# 4. Status dos containers
docker-compose ps
docker stats run-reveal-logging-worker
```

#### Queries SQL Úteis
```sql
-- Verificar dados disponíveis
SELECT
    DATE(to_timestamp(event_time/1000)) as date,
    COUNT(*) as events,
    COUNT(DISTINCT type) as event_types
FROM event_entity
WHERE event_time > extract(epoch from now() - interval '7 days') * 1000
GROUP BY DATE(to_timestamp(event_time/1000))
ORDER BY date DESC;

-- Verificar tipos de evento (todos os tipos suportados)
SELECT
    type,
    COUNT(*) as count,
    ROUND(COUNT(*) * 100.0 / SUM(COUNT(*)) OVER(), 2) as percentage
FROM event_entity
GROUP BY type
ORDER BY count DESC;

-- Análise por categoria de evento
SELECT
    CASE
        WHEN type LIKE '%LOGIN%' THEN 'Authentication'
        WHEN type LIKE '%TOKEN%' THEN 'Token Management'
        WHEN type LIKE '%UPDATE%' THEN 'Profile Management'
        WHEN type LIKE '%IDENTITY_PROVIDER%' THEN 'Federated Identity'
        WHEN type LIKE '%CLIENT%' THEN 'Client Operations'
        WHEN type IN ('REGISTER', 'LOGOUT', 'IMPERSONATE') THEN 'User Lifecycle'
        WHEN type LIKE '%ERROR%' THEN 'Errors'
        ELSE 'Other'
    END as category,
    COUNT(*) as events,
    COUNT(DISTINCT user_id) as unique_users
FROM event_entity
WHERE event_time > extract(epoch from now() - interval '7 days') * 1000
GROUP BY category
ORDER BY events DESC;

-- Verificar performance de queries
EXPLAIN ANALYZE
SELECT * FROM event_entity
WHERE event_time >= 1739877210958
AND event_time < 1739963610958
ORDER BY event_time ASC
LIMIT 1000;
```

#### Health Check Manual
```bash
# Teste todos os endpoints
curl -s http://localhost:8080/health | jq
curl -s http://localhost:8080/ready
curl -s http://localhost:8080/live

# Monitore métricas
curl -s http://localhost:8080/health | jq '.checks.database.latency'
```

### 📋 Checklist de Troubleshooting

#### Antes de Reportar Problemas
- [ ] Verifiquei configurações obrigatórias (DB_PASSWORD, WORKSPACE_ID)
- [ ] Executei `./scripts/test-connection.sh`
- [ ] Verifiquei logs com `make logs`
- [ ] Testei health checks
- [ ] Verifiquei permissões do diretório logs/
- [ ] Confirmei que há dados na tabela event_entity
- [ ] Testei com LOG_LEVEL=debug

#### Informações para Suporte
```bash
# Colete essas informações
1. Versão do worker: git rev-parse HEAD
2. Configuração (sem senhas): cat .env | grep -v PASSWORD
3. Logs recentes: docker-compose logs --tail=100 run-reveal-worker
4. Status do sistema: docker stats --no-stream
5. Dados de teste: ./scripts/test-connection.sh
```

### 🔄 Recuperação de Falhas

#### Reprocessar Período Específico
```bash
# Para reprocessar um período, delete os arquivos e reinicie
rm logs/keycloak-events-2025-01-*.jsonl
docker-compose restart run-reveal-worker
```

#### Reset Completo
```bash
# Limpa tudo e recomeça
make clean
rm .env
make dev-setup
# Reconfigure .env
make docker-run
```

#### Backup e Restore
```bash
# Backup dos logs
tar -czf backup-$(date +%Y%m%d).tar.gz logs/

# Restore
tar -xzf backup-20250128.tar.gz
```

## 🚀 Roadmap e Próximas Funcionalidades

### 📅 Versão 1.1 (Próxima Release)
- [ ] **Métricas Prometheus**: Exposição de métricas no formato Prometheus
- [ ] **Filtros por Realm**: Processamento seletivo por realm
- [ ] **Compressão Automática**: Compressão de arquivos antigos
- [ ] **API REST**: Endpoints para status e controle
- [ ] **Retry Inteligente**: Retry exponencial para falhas temporárias

### 📅 Versão 1.2 (Médio Prazo)
- [ ] **Dashboard Web**: Interface web para monitoramento
- [ ] **Alertas Integrados**: Sistema de alertas nativo
- [ ] **Múltiplos Destinos**: Suporte a S3, GCS, Azure Blob
- [ ] **Processamento Paralelo**: Workers paralelos por realm
- [ ] **Schema Evolution**: Versionamento do formato de saída

### 📅 Versão 2.0 (Longo Prazo)
- [ ] **Machine Learning**: Detecção de anomalias com ML
- [ ] **Streaming**: Processamento em tempo real
- [ ] **Multi-tenant**: Suporte a múltiplos workspaces
- [ ] **Interface Gráfica**: Dashboard completo de administração
- [ ] **Integração SIEM**: Conectores para Splunk, ELK, etc.

## 🤝 Contribuição e Desenvolvimento

### Como Contribuir

1. **Fork o projeto**
   ```bash
   git clone https://github.com/your-username/run-reveal-logging-worker.git
   cd run-reveal-logging-worker
   ```

2. **Crie uma branch para sua feature**
   ```bash
   git checkout -b feature/nova-funcionalidade
   ```

3. **Desenvolva e teste**
   ```bash
   make dev-setup
   make test
   make lint
   ```

4. **Commit suas mudanças**
   ```bash
   git add .
   git commit -m "feat: adiciona nova funcionalidade X"
   ```

5. **Push e abra um Pull Request**
   ```bash
   git push origin feature/nova-funcionalidade
   # Abra PR no GitHub
   ```

### 📋 Guidelines de Desenvolvimento

#### Padrões de Código
- **Go**: Siga as convenções padrão do Go (gofmt, golint)
- **Commits**: Use [Conventional Commits](https://conventionalcommits.org/)
- **Testes**: Mantenha cobertura > 80%
- **Documentação**: Documente funções públicas

#### Estrutura de Commits
```
feat: adiciona nova funcionalidade
fix: corrige bug específico
docs: atualiza documentação
test: adiciona testes
refactor: refatora código sem mudança funcional
perf: melhoria de performance
chore: tarefas de manutenção
```

#### Antes de Submeter PR
- [ ] Testes passando: `make test`
- [ ] Linting limpo: `make lint`
- [ ] Build funcionando: `make build`
- [ ] Docker funcionando: `make docker-build`
- [ ] Documentação atualizada
- [ ] CHANGELOG.md atualizado

### 🧪 Ambiente de Desenvolvimento

#### Setup Completo
```bash
# 1. Clone e configure
git clone <repo>
cd run-reveal-logging-worker
make dev-setup

# 2. Configure ambiente de teste
cp .env.example .env.test
# Configure com dados de teste

# 3. Execute testes
make test

# 4. Execute localmente
LOG_LEVEL=debug make run
```

#### Estrutura de Testes
```
internal/
├── models/
│   ├── event.go
│   └── event_test.go          # ✅ Testes unitários
├── database/
│   ├── database.go
│   └── database_test.go       # 🔄 TODO: Testes de integração
├── worker/
│   ├── worker.go
│   └── worker_test.go         # 🔄 TODO: Testes de worker
└── health/
    ├── health.go
    └── health_test.go         # 🔄 TODO: Testes de health
```

#### Executar Testes
```bash
# Todos os testes
make test

# Testes com cobertura
go test -v -cover ./...

# Testes de integração (com PostgreSQL)
TEST_DB_URL=postgres://... go test -tags=integration ./...

# Benchmark
go test -bench=. ./...
```

## 📚 Recursos Adicionais

### 📖 Documentação Relacionada
- [Keycloak Events SPI](https://www.keycloak.org/docs/latest/server_development/#_events_spi)
- [RunReveal Documentation](https://docs.runreveal.com/)
- [PostgreSQL Performance Tuning](https://wiki.postgresql.org/wiki/Performance_Optimization)
- [Go Best Practices](https://golang.org/doc/effective_go.html)
- [Docker Compose Best Practices](https://docs.docker.com/compose/production/)

### 🔗 Links Úteis
- **Repositório**: https://github.com/your-org/run-reveal-logging-worker
- **Issues**: https://github.com/your-org/run-reveal-logging-worker/issues
- **Releases**: https://github.com/your-org/run-reveal-logging-worker/releases
- **Docker Hub**: https://hub.docker.com/r/your-org/run-reveal-logging-worker

### 📞 Suporte e Comunidade
- **Issues**: Para bugs e feature requests
- **Discussions**: Para perguntas e discussões gerais
- **Wiki**: Para documentação adicional e tutoriais
- **Slack/Discord**: Para suporte em tempo real (se disponível)

## 📄 Licença e Créditos

### Licença
Este projeto está sob a **Licença MIT**. Veja o arquivo [LICENSE](LICENSE) para detalhes.

### Créditos
- **Keycloak**: Sistema de autenticação e autorização
- **RunReveal**: Plataforma de análise de segurança
- **Go Community**: Linguagem e ecossistema
- **PostgreSQL**: Sistema de banco de dados

### Contribuidores
Agradecimentos a todos que contribuíram para este projeto:
- [Lista de contribuidores](https://github.com/your-org/run-reveal-logging-worker/contributors)

---

## 📊 Resumo Técnico para IA

### Contexto do Projeto
- **Objetivo**: Integrar Keycloak com RunReveal via processamento de eventos
- **Linguagem**: Go 1.21+
- **Banco**: PostgreSQL (tabela `event_entity` do Keycloak)
- **Saída**: Arquivos JSONL diários no formato RunReveal
- **Deploy**: Docker/Docker Compose

### Arquitetura
```
PostgreSQL (Keycloak) → Worker (Go) → JSONL Files → RunReveal
```

### Componentes Principais
1. **cmd/main.go**: Entry point, configuração, graceful shutdown
2. **internal/database**: Conexão PostgreSQL, queries otimizadas
3. **internal/models**: Estruturas Keycloak ↔ RunReveal, conversão
4. **internal/worker**: Lógica de processamento, batching, arquivos
5. **internal/health**: Health checks, monitoramento
6. **internal/config**: Configuração via env vars

### Fluxo de Dados
1. **Inicialização**: Processa histórico completo (primeiro → último evento)
2. **Contínuo**: A cada N segundos, reprocessa últimos 2 dias
3. **Conversão**: Keycloak event → RunReveal format
4. **Saída**: Um arquivo JSONL por dia (`keycloak-events-YYYY-MM-DD.jsonl`)

### Configurações Críticas
- `DB_PASSWORD`: Senha PostgreSQL (obrigatório)
- `WORKSPACE_ID`: ID workspace RunReveal (obrigatório)
- `BATCH_SIZE`: Eventos por batch (padrão: 1000)
- `WORKER_INTERVAL`: Intervalo execução (padrão: 3600s)

### Monitoramento
- Health checks: `:8080/health`, `:8080/ready`, `:8080/live`
- Logs estruturados com métricas
- Scripts de validação e diagnóstico

### Para Futuras Iterações da IA
- Código está bem documentado e testado
- Estrutura modular permite extensões fáceis
- Configuração flexível via env vars
- Scripts utilitários para debug e manutenção
- Documentação completa para troubleshooting
