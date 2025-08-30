# 🏗️ Build Guide - RunReveal Logging Worker

## 🚀 Quick Start

### Build para Linux AMD64 (Recomendado)
```bash
# Método mais simples
make build-linux-amd64

# Ou usando o script de build
./build.sh linux/amd64
```

### Build para Todas as Plataformas
```bash
# Cria pacotes para todas as plataformas
make build-all

# Ou usando o script
./build.sh
```

## 📦 Outputs de Build

### Binários Simples
```bash
make build-linux-amd64
# Cria: bin/run-reveal-worker-linux-amd64
```

### Pacotes Completos
```bash
./build.sh linux/amd64
# Cria: dist/run-reveal-worker-{version}-linux-amd64.tar.gz
```

## 📋 Comandos Disponíveis

### Make Targets
| Comando | Descrição |
|---------|-----------|
| `make build-linux-amd64` | Build para Linux AMD64 |
| `make build-linux` | Build para todas arquiteturas Linux |
| `make build-all` | Build para todas as plataformas |
| `make build` | Build para plataforma atual |
| `make release` | Cria release completo |
| `make test` | Executa testes |
| `make clean` | Limpa arquivos de build |

### Script de Build
```bash
# Plataforma específica
./build.sh linux/amd64
./build.sh linux/arm64
./build.sh darwin/amd64
./build.sh windows/amd64

# Múltiplas plataformas
./build.sh linux/amd64 linux/arm64

# Todas as plataformas
./build.sh
```

## 🎯 Plataformas Suportadas

| OS | Arquitetura | Status | Uso |
|----|-------------|--------|-----|
| **Linux** | **AMD64** | ✅ **Recomendado** | Servidores |
| Linux | ARM64 | ✅ Suportado | ARM servers |
| macOS | AMD64 | ✅ Suportado | Desenvolvimento |
| macOS | ARM64 | ✅ Suportado | Desenvolvimento (M1/M2) |
| Windows | AMD64 | ✅ Suportado | Desenvolvimento |

## 📁 Estrutura dos Pacotes

### Pacote Linux (.tar.gz)
```
run-reveal-worker-{version}-linux-amd64/
├── run-reveal-worker          # Binário executável
├── config.json.example        # Configuração de exemplo
├── install.sh                 # Script de instalação
├── README.md                  # Documentação
├── PARALLEL_PROCESSING.md     # Guia de paralelismo
├── INCREMENTAL_PROCESSING.md  # Guia incremental
└── VERSION                    # Informações de versão
```

### Pacote Windows (.zip)
```
run-reveal-worker-{version}-windows-amd64/
├── run-reveal-worker.exe      # Executável Windows
├── config.json.example        # Configuração de exemplo
├── README.md                  # Documentação
└── VERSION                    # Informações de versão
```

## 🔧 Configuração de Build

### Variáveis de Ambiente
```bash
# Versão personalizada
VERSION=v1.0.0 make build-linux-amd64

# Commit específico
GIT_COMMIT=abc123 ./build.sh linux/amd64
```

### Build Flags
O build inclui automaticamente:
- **Versão**: Git tag ou "dev"
- **Build Time**: Timestamp UTC
- **Git Commit**: Hash do commit atual
- **Otimizações**: `-s -w` para reduzir tamanho

## 🚀 Instalação no Linux

### Método 1: Script Automático
```bash
# Extrair pacote
tar -xzf run-reveal-worker-{version}-linux-amd64.tar.gz
cd run-reveal-worker-{version}-linux-amd64/

# Instalar (requer sudo)
sudo ./install.sh
```

### Método 2: Manual
```bash
# Extrair e copiar binário
tar -xzf run-reveal-worker-{version}-linux-amd64.tar.gz
sudo cp run-reveal-worker-{version}-linux-amd64/run-reveal-worker /usr/local/bin/

# Copiar configuração
sudo mkdir -p /etc/run-reveal
sudo cp run-reveal-worker-{version}-linux-amd64/config.json.example /etc/run-reveal/config.json

# Criar diretórios de dados
sudo mkdir -p /var/lib/run-reveal /var/log/run-reveal
```

## 🐳 Build com Docker

### Dockerfile Multi-stage
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN make build-linux-amd64

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/run-reveal-worker-linux-amd64 ./run-reveal-worker
CMD ["./run-reveal-worker"]
```

### Build Docker Image
```bash
make docker-build
```

## 🔍 Verificação do Build

### Verificar Binário
```bash
# Informações do arquivo
file bin/run-reveal-worker-linux-amd64

# Tamanho
ls -lh bin/run-reveal-worker-linux-amd64

# Versão
./bin/run-reveal-worker-linux-amd64 --version
```

### Testar Execução
```bash
# Help
./bin/run-reveal-worker-linux-amd64 --help

# Teste rápido (requer config.json)
./bin/run-reveal-worker-linux-amd64
```

## 🛠️ Troubleshooting

### Problemas Comuns

#### 1. "Go not found"
```bash
# Instalar Go
wget https://go.dev/dl/go1.21.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

#### 2. "Permission denied"
```bash
# Tornar script executável
chmod +x build.sh

# Tornar binário executável
chmod +x bin/run-reveal-worker-linux-amd64
```

#### 3. "Module not found"
```bash
# Baixar dependências
go mod download
go mod tidy
```

## 📊 Build Performance

### Tempos Típicos
- **Single platform**: ~30 segundos
- **All platforms**: ~2 minutos
- **With tests**: +30 segundos

### Tamanhos de Binário
- **Linux AMD64**: ~6-8 MB
- **Windows AMD64**: ~7-9 MB
- **macOS ARM64**: ~6-8 MB

## 🎯 Recomendações

### Para Produção
1. **Use Linux AMD64** para servidores
2. **Execute testes** antes do build: `make test`
3. **Use versões tagged** para releases
4. **Verifique checksums** dos pacotes

### Para Desenvolvimento
1. **Use build local**: `make build`
2. **Execute com hot reload** durante desenvolvimento
3. **Use Docker** para testes de ambiente

### Para CI/CD
```yaml
# GitHub Actions example
- name: Build for Linux
  run: make build-linux-amd64

- name: Create Release Package
  run: ./build.sh linux/amd64

- name: Upload Artifacts
  uses: actions/upload-artifact@v3
  with:
    name: linux-amd64
    path: dist/*.tar.gz
```

## 🎉 Conclusão

O sistema de build está configurado para:
- ✅ **Builds rápidos e confiáveis**
- ✅ **Múltiplas plataformas**
- ✅ **Pacotes prontos para distribuição**
- ✅ **Scripts de instalação incluídos**
- ✅ **Documentação completa**

Para build de produção para Linux AMD64:
```bash
make build-linux-amd64
```

Para pacote completo de distribuição:
```bash
./build.sh linux/amd64
```
