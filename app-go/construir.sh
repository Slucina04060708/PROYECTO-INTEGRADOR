#!/usr/bin/env sh
# Compila los tres programas a bin/ (Linux/macOS). Ejecutar desde app-go o con la ruta completa.
set -e
cd "$(dirname "$0")"
mkdir -p bin
go build ./...
go build -o bin/servidor ./cmd/server
go build -o bin/cliente ./cmd/client
go build -o bin/interfaz ./cmd/gui
echo "[OK] bin/servidor  bin/cliente  bin/interfaz"
