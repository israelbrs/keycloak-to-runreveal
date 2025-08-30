#!/bin/bash

# Script para testar a conexão com o banco de dados PostgreSQL

set -e

# Carrega variáveis do .env se existir
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Valores padrão
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_NAME=${DB_NAME:-keycloak}
DB_USER=${DB_USER:-keycloak_user}

echo "Testando conexão com PostgreSQL..."
echo "Host: $DB_HOST"
echo "Port: $DB_PORT"
echo "Database: $DB_NAME"
echo "User: $DB_USER"
echo ""

# Testa se o PostgreSQL está rodando
if ! command -v psql &> /dev/null; then
    echo "❌ psql não encontrado. Instale o PostgreSQL client."
    exit 1
fi

# Testa conexão
if PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT 1;" > /dev/null 2>&1; then
    echo "✅ Conexão com PostgreSQL bem-sucedida!"
else
    echo "❌ Falha na conexão com PostgreSQL!"
    echo "Verifique as configurações no arquivo .env"
    exit 1
fi

# Testa se a tabela event_entity existe
if PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT COUNT(*) FROM public.event_entity;" > /dev/null 2>&1; then
    # Conta eventos na tabela
    EVENT_COUNT=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -t -c "SELECT COUNT(*) FROM public.event_entity;" | xargs)
    echo "✅ Tabela event_entity encontrada com $EVENT_COUNT eventos"
    
    # Mostra alguns eventos de exemplo
    if [ "$EVENT_COUNT" -gt 0 ]; then
        echo ""
        echo "📋 Últimos 3 eventos:"
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
            SELECT 
                id, 
                type, 
                ip_address, 
                realm_id,
                to_timestamp(event_time/1000) as event_time
            FROM public.event_entity 
            ORDER BY event_time DESC 
            LIMIT 3;
        "
    fi
else
    echo "❌ Tabela event_entity não encontrada!"
    echo "Execute o script de inicialização do banco de dados."
    exit 1
fi

echo ""
echo "🎉 Teste de conexão concluído com sucesso!"
