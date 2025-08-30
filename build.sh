#!/bin/bash

# Script de build para RunReveal Logging Worker
# Suporta múltiplas arquiteturas e sistemas operacionais

set -e

# Configurações
APP_NAME="keycloak-to-run-reveal-worker"
VERSION=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=${GIT_COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")}

# Diretórios
BUILD_DIR="./build"
DIST_DIR="./dist"

# Cores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Função para log
log() {
    echo -e "${GREEN}[BUILD]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

# Função para limpeza
cleanup() {
    log "Limpando diretórios de build..."
    rm -rf "$BUILD_DIR"
    rm -rf "$DIST_DIR"
    mkdir -p "$BUILD_DIR"
    mkdir -p "$DIST_DIR"
}

# Função para build
build_binary() {
    local os=$1
    local arch=$2
    local output_name="${APP_NAME}"
    
    if [ "$os" = "windows" ]; then
        output_name="${APP_NAME}.exe"
    fi
    
    local output_path="${BUILD_DIR}/${APP_NAME}-${os}-${arch}/${output_name}"
    
    log "Building ${APP_NAME} para ${os}/${arch}..."
    
    # Cria diretório de saída
    mkdir -p "$(dirname "$output_path")"
    
    # Build flags
    local ldflags="-s -w"
    ldflags="$ldflags -X main.Version=${VERSION}"
    ldflags="$ldflags -X main.BuildTime=${BUILD_TIME}"
    ldflags="$ldflags -X main.GitCommit=${GIT_COMMIT}"
    
    # Executa build
    GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build \
        -ldflags "$ldflags" \
        -o "$output_path" \
        ./cmd/worker
    
    if [ $? -eq 0 ]; then
        info "✅ Build concluído: $output_path"
        
        # Mostra informações do binário
        local size=$(du -h "$output_path" | cut -f1)
        info "   Tamanho: $size"
        
        return 0
    else
        error "❌ Falha no build para ${os}/${arch}"
        return 1
    fi
}

# Função para criar pacote
create_package() {
    local os=$1
    local arch=$2
    local binary_name="${APP_NAME}"
    
    if [ "$os" = "windows" ]; then
        binary_name="${APP_NAME}.exe"
    fi
    
    local build_path="${BUILD_DIR}/${APP_NAME}-${os}-${arch}"
    local package_name="${APP_NAME}-${VERSION}-${os}-${arch}"
    
    if [ ! -f "${build_path}/${binary_name}" ]; then
        warn "Binário não encontrado para ${os}/${arch}, pulando empacotamento"
        return 1
    fi
    
    log "Criando pacote para ${os}/${arch}..."
    
    # Cria diretório temporário para o pacote
    local temp_dir="${BUILD_DIR}/temp-${package_name}"
    mkdir -p "$temp_dir"
    
    # Copia binário
    cp "${build_path}/${binary_name}" "$temp_dir/"
    
    # Copia arquivos de configuração e documentação
    cp config.json.example "$temp_dir/"
    cp README.md "$temp_dir/"
    cp PARALLEL_PROCESSING.md "$temp_dir/" 2>/dev/null || true
    cp INCREMENTAL_PROCESSING.md "$temp_dir/" 2>/dev/null || true
    
    # Cria arquivo de versão
    cat > "$temp_dir/VERSION" << EOF
Version: ${VERSION}
Build Time: ${BUILD_TIME}
Git Commit: ${GIT_COMMIT}
OS: ${os}
Architecture: ${arch}
EOF
    
    # Cria script de instalação para Linux
    if [ "$os" = "linux" ]; then
        cat > "$temp_dir/install.sh" << 'EOF'
#!/bin/bash
# Script de instalação do RunReveal Logging Worker

set -e

INSTALL_DIR="/usr/local/bin"
CONFIG_DIR="/etc/run-reveal"
DATA_DIR="/var/lib/run-reveal"
LOG_DIR="/var/log/run-reveal"

echo "🚀 Instalando RunReveal Logging Worker..."

# Verifica se é root
if [ "$EUID" -ne 0 ]; then
    echo "❌ Este script deve ser executado como root"
    exit 1
fi

# Cria diretórios
mkdir -p "$CONFIG_DIR" "$DATA_DIR" "$LOG_DIR"

# Copia binário
cp run-reveal-worker "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/run-reveal-worker"

# Copia configuração se não existir
if [ ! -f "$CONFIG_DIR/config.json" ]; then
    cp config.json.example "$CONFIG_DIR/config.json"
    echo "📄 Configuração copiada para $CONFIG_DIR/config.json"
fi

# Cria usuário de serviço se não existir
if ! id "run-reveal" &>/dev/null; then
    useradd -r -s /bin/false -d "$DATA_DIR" run-reveal
    echo "👤 Usuário 'run-reveal' criado"
fi

# Define permissões
chown -R run-reveal:run-reveal "$DATA_DIR" "$LOG_DIR"
chown run-reveal:run-reveal "$CONFIG_DIR/config.json"

echo "✅ Instalação concluída!"
echo "📋 Próximos passos:"
echo "   1. Edite a configuração: $CONFIG_DIR/config.json"
echo "   2. Execute: $INSTALL_DIR/run-reveal-worker"
EOF
        chmod +x "$temp_dir/install.sh"
    fi
    
    # Cria arquivo compactado
    cd "$BUILD_DIR"
    if [ "$os" = "windows" ]; then
        # ZIP para Windows
        zip -r "../${DIST_DIR}/${package_name}.zip" "temp-${package_name}/" > /dev/null
        info "📦 Pacote criado: ${DIST_DIR}/${package_name}.zip"
    else
        # TAR.GZ para Linux/macOS
        tar -czf "../${DIST_DIR}/${package_name}.tar.gz" "temp-${package_name}/"
        info "📦 Pacote criado: ${DIST_DIR}/${package_name}.tar.gz"
    fi
    cd - > /dev/null
    
    # Remove diretório temporário
    rm -rf "$temp_dir"
}

# Função principal
main() {
    log "🚀 Iniciando build do RunReveal Logging Worker"
    log "Versão: $VERSION"
    log "Build Time: $BUILD_TIME"
    log "Git Commit: $GIT_COMMIT"
    
    # Limpeza inicial
    cleanup
    
    # Verifica se Go está instalado
    if ! command -v go &> /dev/null; then
        error "Go não está instalado ou não está no PATH"
        exit 1
    fi
    
    # Mostra versão do Go
    info "Go version: $(go version)"
    
    # Verifica se estamos em um projeto Go válido
    if [ ! -f "go.mod" ]; then
        error "go.mod não encontrado. Execute este script no diretório raiz do projeto."
        exit 1
    fi
    
    # Download de dependências
    log "Baixando dependências..."
    go mod download
    go mod tidy
    
    # Builds para diferentes plataformas
    local platforms=(
        "linux/amd64"
        "linux/arm64"
        "darwin/amd64"
        "darwin/arm64"
        "windows/amd64"
    )
    
    # Se argumento específico foi passado, usa apenas ele
    if [ $# -gt 0 ]; then
        platforms=("$@")
    fi
    
    local success_count=0
    local total_count=${#platforms[@]}
    
    for platform in "${platforms[@]}"; do
        IFS='/' read -r os arch <<< "$platform"
        
        if build_binary "$os" "$arch"; then
            create_package "$os" "$arch"
            ((success_count++))
        fi
    done
    
    # Resumo
    log "📊 Resumo do Build:"
    info "   Sucessos: $success_count/$total_count"
    
    if [ -d "$DIST_DIR" ] && [ "$(ls -A $DIST_DIR)" ]; then
        info "   Pacotes criados em: $DIST_DIR"
        ls -la "$DIST_DIR"
    fi
    
    if [ $success_count -eq $total_count ]; then
        log "🎉 Todos os builds foram concluídos com sucesso!"
    else
        warn "⚠️  Alguns builds falharam"
    fi
}

# Executa função principal
main "$@"
