# Build stage
FROM golang:1.21-alpine AS builder

# Instala dependências necessárias
RUN apk add --no-cache git ca-certificates tzdata

# Define o diretório de trabalho
WORKDIR /app

# Copia os arquivos de dependências
COPY go.mod go.sum ./

# Baixa as dependências
RUN go mod download

# Copia o código fonte
COPY . .

# Compila a aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/main.go

# Runtime stage
FROM alpine:latest

# Instala ca-certificates e timezone data
RUN apk --no-cache add ca-certificates tzdata

# Cria usuário não-root
RUN adduser -D -s /bin/sh appuser

# Define o diretório de trabalho
WORKDIR /app

# Copia o binário do stage de build
COPY --from=builder /app/main .

# Cria diretório de logs
RUN mkdir -p /app/logs && chown -R appuser:appuser /app

# Muda para usuário não-root
USER appuser

# Expõe a porta (se necessário no futuro)
EXPOSE 8080

# Comando para executar a aplicação
CMD ["./main"]
