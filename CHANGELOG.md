# Changelog

Todas as mudanças notáveis neste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
e este projeto adere ao [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-01-28

### Adicionado
- Worker inicial para processar eventos do Keycloak
- Conexão com PostgreSQL para ler tabela `event_entity`
- Conversão de eventos para formato RunReveal
- Geração de arquivos JSONL organizados por dia
- Processamento em lotes para melhor performance
- Suporte a timezone configurável (padrão: America/Sao_Paulo)
- Logs estruturados com diferentes níveis
- Configuração via variáveis de ambiente
- Docker e Docker Compose para deployment
- Health checks para monitoramento
- Graceful shutdown
- Scripts de setup e validação
- Testes unitários
- CI/CD com GitHub Actions
- Documentação completa

### Funcionalidades
- **Processamento Inicial**: Processa todos os dias com eventos existentes
- **Processamento Contínuo**: Executa periodicamente para capturar novos eventos
- **Formato JSONL**: Gera arquivos no formato JSON Lines
- **Organização por Data**: Um arquivo por dia (keycloak-events-YYYY-MM-DD.jsonl)
- **Conversão de Dados**: Mapeia campos do Keycloak para formato RunReveal
- **Tratamento de Erros**: Log de erros e continuidade do processamento
- **Monitoramento**: Health checks e métricas básicas

### Configurações Suportadas
- Conexão com banco de dados PostgreSQL
- Configurações do RunReveal (workspace, source, TTL)
- Configurações do worker (intervalo, batch size, diretório de saída)
- Configurações de logging e timezone

### Estrutura de Arquivos
```
keycloak-events-2025-01-28.jsonl
keycloak-events-2025-01-29.jsonl
...
```

### Campos Mapeados
- `event_time` → `eventTime` (convertido de milissegundos para ISO 8601)
- `ip_address` → `srcIP`
- `type` → `eventName`
- `details_json` → `tags` (parseado como JSON)
- `user_id`, `client_id`, `session_id` → `actor`
- Evento original → `rawLog`

### Tipos de Evento Suportados
- LOGIN
- CODE_TO_TOKEN
- LOGIN_ERROR
- Todos os outros tipos de evento do Keycloak

## [Unreleased]

### Planejado
- Métricas Prometheus
- Alertas para falhas
- Compressão de arquivos antigos
- Suporte a múltiplos realms
- Filtros por tipo de evento
- API REST para status
- Dashboard de monitoramento
