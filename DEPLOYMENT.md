# Guia de Deployment

Este documento descreve como fazer o deployment do Run Reveal Logging Worker em diferentes ambientes.

## Pré-requisitos

- Docker e Docker Compose instalados
- Acesso ao banco PostgreSQL do Keycloak
- Workspace ID do RunReveal configurado

## Deployment com Docker Compose

### 1. Desenvolvimento/Teste

```bash
# Clone o repositório
git clone <repository-url>
cd run-reveal-logging-worker

# Configure o ambiente
cp .env.example .env
# Edite o arquivo .env com suas configurações

# Execute com Docker Compose
make docker-run
# ou
docker-compose up -d
```

### 2. Produção

```bash
# Use o arquivo de produção
docker-compose -f docker-compose.prod.yml up -d

# Monitore os logs
docker-compose -f docker-compose.prod.yml logs -f run-reveal-worker
```

## Configuração de Ambiente

### Variáveis Obrigatórias

```bash
# Banco de dados
DB_HOST=your-postgres-host
DB_PASSWORD=your-password
DB_NAME=keycloak
DB_USER=keycloak_user

# RunReveal
WORKSPACE_ID=your-workspace-id
```

### Variáveis Opcionais

```bash
# Banco de dados
DB_PORT=5432
DB_SSL_MODE=require  # Para produção

# RunReveal
SOURCE_ID=keycloak-events
SOURCE_TYPE=keycloak
SOURCE_TTL=2592000

# Worker
OUTPUT_DIR=/app/logs
BATCH_SIZE=1000
WORKER_INTERVAL=3600
LOG_LEVEL=info
TIMEZONE=America/Sao_Paulo
```

## Monitoramento

### Health Checks

O worker expõe endpoints de health check na porta 8080:

- `GET /health` - Status completo da aplicação
- `GET /ready` - Verifica se está pronto para processar
- `GET /live` - Verifica se está vivo

### Logs

```bash
# Logs do container
docker-compose logs -f run-reveal-worker

# Logs dos arquivos gerados
ls -la logs/
tail -f logs/keycloak-events-$(date +%Y-%m-%d).jsonl
```

### Métricas

O worker registra métricas nos logs:
- Eventos processados
- Arquivos gerados
- Tempo de processamento
- Erros

## Backup e Recuperação

### Backup dos Logs

```bash
# Backup diário
tar -czf backup-$(date +%Y%m%d).tar.gz logs/

# Sincronização com S3 (exemplo)
aws s3 sync logs/ s3://your-bucket/keycloak-logs/
```

### Recuperação

```bash
# Restaurar logs
tar -xzf backup-20250128.tar.gz

# Reprocessar período específico
# (implementar flag de data no worker se necessário)
```

## Troubleshooting

### Problemas Comuns

1. **Worker não inicia**
   ```bash
   # Verifique as configurações
   docker-compose logs run-reveal-worker
   
   # Teste conexão com banco
   ./scripts/test-connection.sh
   ```

2. **Arquivos não são gerados**
   ```bash
   # Verifique permissões
   ls -la logs/
   
   # Verifique se há eventos no banco
   ./scripts/test-connection.sh
   ```

3. **Performance lenta**
   ```bash
   # Ajuste o batch size
   BATCH_SIZE=2000
   
   # Monitore recursos
   docker stats run-reveal-logging-worker-prod
   ```

### Logs de Debug

```bash
# Ative logs detalhados
LOG_LEVEL=debug docker-compose up -d

# Monitore em tempo real
docker-compose logs -f --tail=100 run-reveal-worker
```

## Scaling

### Horizontal Scaling

Para processar múltiplos realms ou aumentar throughput:

```yaml
# docker-compose.scale.yml
services:
  run-reveal-worker-realm1:
    extends:
      service: run-reveal-worker
    environment:
      - SOURCE_ID=keycloak-events-realm1
      - REALM_FILTER=realm1

  run-reveal-worker-realm2:
    extends:
      service: run-reveal-worker
    environment:
      - SOURCE_ID=keycloak-events-realm2
      - REALM_FILTER=realm2
```

### Vertical Scaling

```yaml
# Ajuste recursos no docker-compose.prod.yml
deploy:
  resources:
    limits:
      memory: 1G
      cpus: '1.0'
    reservations:
      memory: 512M
      cpus: '0.5'
```

## Segurança

### Rede

```yaml
# Isole a rede
networks:
  keycloak-network:
    external: true
```

### Secrets

```bash
# Use Docker secrets para senhas
echo "your-password" | docker secret create db_password -

# Referencie no compose
secrets:
  - db_password
```

### SSL/TLS

```bash
# Configure SSL para banco
DB_SSL_MODE=require
DB_SSL_CERT=/path/to/client-cert.pem
DB_SSL_KEY=/path/to/client-key.pem
DB_SSL_ROOT_CERT=/path/to/ca-cert.pem
```

## Manutenção

### Rotação de Logs

```bash
# Configurado automaticamente via logrotate
# Arquivos são comprimidos após 1 dia
# Mantidos por 30 dias
```

### Updates

```bash
# Rebuild da imagem
docker-compose build --no-cache

# Deploy sem downtime
docker-compose up -d --force-recreate
```

### Backup da Configuração

```bash
# Backup das configurações
cp .env .env.backup
cp docker-compose.prod.yml docker-compose.prod.yml.backup
```
