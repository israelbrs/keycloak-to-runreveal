#!/bin/bash

# Script para validar arquivos JSONL gerados pelo worker

set -e

# Diretório padrão dos logs
LOGS_DIR=${1:-"./logs"}

echo "🔍 Validando arquivos JSONL em: $LOGS_DIR"

if [ ! -d "$LOGS_DIR" ]; then
    echo "❌ Diretório $LOGS_DIR não encontrado!"
    exit 1
fi

# Conta arquivos JSONL
JSONL_FILES=$(find "$LOGS_DIR" -name "*.jsonl" | wc -l)

if [ "$JSONL_FILES" -eq 0 ]; then
    echo "❌ Nenhum arquivo JSONL encontrado em $LOGS_DIR"
    exit 1
fi

echo "📁 Encontrados $JSONL_FILES arquivo(s) JSONL"

# Valida cada arquivo
TOTAL_EVENTS=0
VALID_FILES=0
INVALID_FILES=0

for file in "$LOGS_DIR"/*.jsonl; do
    if [ -f "$file" ]; then
        filename=$(basename "$file")
        echo ""
        echo "📄 Validando: $filename"
        
        # Conta linhas no arquivo
        line_count=$(wc -l < "$file")
        echo "   📊 Linhas: $line_count"
        
        if [ "$line_count" -eq 0 ]; then
            echo "   ⚠️  Arquivo vazio"
            continue
        fi
        
        # Valida JSON em cada linha
        invalid_lines=0
        line_number=1
        
        while IFS= read -r line; do
            if [ -n "$line" ]; then
                if ! echo "$line" | jq . > /dev/null 2>&1; then
                    echo "   ❌ Linha $line_number: JSON inválido"
                    invalid_lines=$((invalid_lines + 1))
                    
                    # Mostra apenas os primeiros 5 erros
                    if [ "$invalid_lines" -le 5 ]; then
                        echo "      $line" | head -c 100
                        echo "..."
                    fi
                fi
            fi
            line_number=$((line_number + 1))
        done < "$file"
        
        if [ "$invalid_lines" -eq 0 ]; then
            echo "   ✅ JSON válido em todas as linhas"
            VALID_FILES=$((VALID_FILES + 1))
            
            # Valida estrutura RunReveal em uma amostra
            echo "   🔍 Validando estrutura RunReveal..."
            sample_line=$(head -n 1 "$file")
            
            # Verifica campos obrigatórios
            required_fields=("workspaceID" "sourceID" "sourceType" "eventTime" "eventName" "srcIP")
            missing_fields=0
            
            for field in "${required_fields[@]}"; do
                if ! echo "$sample_line" | jq -e ".$field" > /dev/null 2>&1; then
                    echo "   ⚠️  Campo obrigatório ausente: $field"
                    missing_fields=$((missing_fields + 1))
                fi
            done
            
            if [ "$missing_fields" -eq 0 ]; then
                echo "   ✅ Estrutura RunReveal válida"
            else
                echo "   ⚠️  $missing_fields campo(s) obrigatório(s) ausente(s)"
            fi
            
        else
            echo "   ❌ $invalid_lines linha(s) com JSON inválido"
            INVALID_FILES=$((INVALID_FILES + 1))
        fi
        
        TOTAL_EVENTS=$((TOTAL_EVENTS + line_count))
    fi
done

echo ""
echo "📊 Resumo da validação:"
echo "   📁 Arquivos válidos: $VALID_FILES"
echo "   ❌ Arquivos inválidos: $INVALID_FILES"
echo "   📊 Total de eventos: $TOTAL_EVENTS"

# Mostra estatísticas por dia se jq estiver disponível
if command -v jq &> /dev/null; then
    echo ""
    echo "📈 Estatísticas por tipo de evento:"
    
    for file in "$LOGS_DIR"/*.jsonl; do
        if [ -f "$file" ] && [ -s "$file" ]; then
            filename=$(basename "$file")
            echo "   📄 $filename:"
            
            # Conta eventos por tipo
            cat "$file" | jq -r '.eventName' | sort | uniq -c | sort -nr | head -10 | while read count event; do
                echo "      $event: $count"
            done
        fi
    done
fi

if [ "$INVALID_FILES" -eq 0 ]; then
    echo ""
    echo "🎉 Todos os arquivos são válidos!"
    exit 0
else
    echo ""
    echo "❌ Encontrados arquivos inválidos. Verifique os logs do worker."
    exit 1
fi
