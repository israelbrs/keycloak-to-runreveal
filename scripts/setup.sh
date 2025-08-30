#!/bin/bash

# Script de setup do ambiente de desenvolvimento

set -e

echo "🚀 Configurando ambiente Run Reveal Logging Worker..."

# Verifica se Go está instalado
if ! command -v go &> /dev/null; then
    echo "❌ Go não encontrado. Instale Go 1.21 ou superior."
    echo "   https://golang.org/doc/install"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✅ Go $GO_VERSION encontrado"

# Verifica se Docker está instalado
if ! command -v docker &> /dev/null; then
    echo "⚠️  Docker não encontrado. Instale Docker para usar containers."
    echo "   https://docs.docker.com/get-docker/"
else
    echo "✅ Docker encontrado"
fi

# Verifica se Docker Compose está instalado
if ! command -v docker-compose &> /dev/null; then
    echo "⚠️  Docker Compose não encontrado. Instale para usar docker-compose.yml"
else
    echo "✅ Docker Compose encontrado"
fi

# Cria arquivo .env se não existir
if [ ! -f .env ]; then
    echo "📝 Criando arquivo .env..."
    cp .env.example .env
    echo "✅ Arquivo .env criado. Configure suas variáveis de ambiente."
else
    echo "✅ Arquivo .env já existe"
fi

# Cria diretórios necessários
echo "📁 Criando diretórios..."
mkdir -p bin
mkdir -p logs
mkdir -p tmp
echo "✅ Diretórios criados"

# Instala dependências Go
echo "📦 Instalando dependências Go..."
go mod download
go mod tidy
echo "✅ Dependências instaladas"

# Verifica se make está disponível
if command -v make &> /dev/null; then
    echo "✅ Make encontrado"
    echo ""
    echo "🎯 Comandos disponíveis:"
    echo "   make help          - Lista todos os comandos"
    echo "   make build         - Compila a aplicação"
    echo "   make run           - Executa a aplicação"
    echo "   make test          - Executa testes"
    echo "   make docker-build  - Constrói imagem Docker"
    echo "   make docker-run    - Executa com Docker Compose"
else
    echo "⚠️  Make não encontrado. Use comandos Go diretamente:"
    echo "   go build -o bin/run-reveal-worker cmd/main.go"
    echo "   ./bin/run-reveal-worker"
fi

echo ""
echo "📋 Próximos passos:"
echo "1. Configure o arquivo .env com suas credenciais"
echo "2. Teste a conexão: ./scripts/test-connection.sh"
echo "3. Execute o worker: make run (ou go run cmd/main.go)"

echo ""
echo "🎉 Setup concluído com sucesso!"
