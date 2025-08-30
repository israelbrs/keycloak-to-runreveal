.PHONY: build run test clean docker-build docker-run docker-stop deps fmt vet build-linux build-linux-amd64 build-all release

# Variáveis
BINARY_NAME=keycloak-to-run-reveal-worker
DOCKER_IMAGE=run-reveal-logging-worker
GO_VERSION=1.21
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags
LDFLAGS=-s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)

# Build da aplicação
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin/
	@go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME) cmd/worker/main.go

# Build para Linux AMD64 (mais comum para servidores)
build-linux-amd64:
	@echo "Building $(BINARY_NAME) for Linux AMD64..."
	@mkdir -p bin/
	@GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build \
		-ldflags "$(LDFLAGS)" \
		-o bin/$(BINARY_NAME)-linux-amd64 \
		cmd/worker/main.go
	@echo "✅ Binary created: bin/$(BINARY_NAME)-linux-amd64"
	@ls -lh bin/$(BINARY_NAME)-linux-amd64

# Build para Linux (todas as arquiteturas)
build-linux:
	@echo "Building $(BINARY_NAME) for Linux (all architectures)..."
	@./build.sh linux/amd64 linux/arm64

# Build para todas as plataformas
build-all:
	@echo "Building $(BINARY_NAME) for all platforms..."
	@./build.sh

# Criação de release completo
release: clean deps test build-all
	@echo "✅ Release packages created in ./dist/"

# Executa a aplicação
run: build
	@echo "Running $(BINARY_NAME)..."
	@./bin/$(BINARY_NAME)

# Executa os testes
test:
	@echo "Running tests..."
	@go test -v ./...

# Limpa arquivos gerados
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf logs/
	@docker-compose down -v 2>/dev/null || true

# Build da imagem Docker
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .

# Executa com Docker Compose
docker-run:
	@echo "Starting with Docker Compose..."
	@docker-compose up -d

# Para os containers Docker
docker-stop:
	@echo "Stopping Docker containers..."
	@docker-compose down

# Instala dependências
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Formata o código
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Executa o vet
vet:
	@echo "Running go vet..."
	@go vet ./...

# Executa linting completo
lint: fmt vet
	@echo "Linting completed"

# Setup do ambiente de desenvolvimento
dev-setup:
	@echo "Setting up development environment..."
	@cp config.json.example config.json
	@mkdir -p logs
	@echo "Please edit config.json file with your configuration"

# Logs do Docker
logs:
	@docker-compose logs -f run-reveal-worker

# Status dos containers
status:
	@docker-compose ps

# Rebuild completo
rebuild: clean docker-build docker-run

# Help
help:
	@echo "🚀 RunReveal Logging Worker - Build System"
	@echo ""
	@echo "📦 Build Commands:"
	@echo "  build            - Build for current platform"
	@echo "  build-linux-amd64 - Build for Linux AMD64 (recommended for servers)"
	@echo "  build-linux      - Build for all Linux architectures"
	@echo "  build-all        - Build for all platforms"
	@echo "  release          - Create complete release packages"
	@echo ""
	@echo "🔧 Development Commands:"
	@echo "  run              - Run the application"
	@echo "  test             - Run tests"
	@echo "  deps             - Install dependencies"
	@echo "  fmt              - Format code"
	@echo "  vet              - Run go vet"
	@echo "  lint             - Run complete linting"
	@echo "  dev-setup        - Setup development environment"
	@echo ""
	@echo "🐳 Docker Commands:"
	@echo "  docker-build     - Build Docker image"
	@echo "  docker-run       - Run with Docker Compose"
	@echo "  docker-stop      - Stop Docker containers"
	@echo "  logs             - Show Docker logs"
	@echo "  status           - Show container status"
	@echo ""
	@echo "🧹 Utility Commands:"
	@echo "  clean            - Clean generated files"
	@echo "  rebuild          - Clean rebuild and run"
	@echo "  help             - Show this help"
	@echo ""
	@echo "💡 Examples:"
	@echo "  make build-linux-amd64    # Build for Linux servers"
	@echo "  make release              # Create full release"
	@echo "  make test                 # Run tests"
