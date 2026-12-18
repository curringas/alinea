#!/bin/bash
# Genera los recursos de Windows que Go incrusta en alinea.exe: manifiesto (ID 1), icono (grupo
# ID 2: IconId 2 en la ventana) e información de versión (nombre «Alinea» y número de VERSION;
# la pide la firma de código). Lo llaman mac/construir.sh y la compilación de GitHub.
set -e
cd "$(dirname "$0")/.."
VERSION="$(tr -d ' \n' < ../VERSION)"
IFS=. read -r MA MI PA <<< "${VERSION%%[-+]*}"
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1 -64 \
  -manifest windows/alinea.manifest -icon windows/alinea.ico \
  -product-name Alinea -product-version "$VERSION" -file-version "$VERSION" \
  -ver-major "$MA" -ver-minor "$MI" -ver-patch "$PA" -ver-build 0 \
  -product-ver-major "$MA" -product-ver-minor "$MI" -product-ver-patch "$PA" -product-ver-build 0 \
  -o cmd/alinea/rsrc_windows_amd64.syso windows/versioninfo.json
echo "Generado cmd/alinea/rsrc_windows_amd64.syso (Alinea $VERSION)"
