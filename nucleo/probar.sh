#!/bin/bash
# Pruebas del núcleo: formato, análisis estático, pruebas y compilación para Mac y Windows.
set -e
cd "$(dirname "$0")"
test -z "$(gofmt -l .)" || { echo "Sin formatear:"; gofmt -l .; exit 1; }
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
go test ./...
GOOS=windows GOARCH=amd64 go build -o /dev/null ./cmd/alinea
GOOS=darwin GOARCH=amd64 go build -o /dev/null ./cmd/alinea
./comprobar-js.py
# Las páginas en inglés (traducidas al servirlas) también tienen que tener el JavaScript bien.
EN="$(mktemp -d)"; ALINEA_EXPORTAR_EN="$EN" go test ./internal/idioma -run TestExportar -count=1 >/dev/null
./comprobar-js.py "$EN"; rm -rf "$EN"
go run ./cmd/alinea-catalogo validar internal/catalogo/catalogo.json
echo "Todo correcto."
