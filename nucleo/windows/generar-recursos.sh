#!/bin/bash
# Genera los recursos de Windows (icono + manifiesto) que Go incrusta en alinea.exe.
# Con manifiesto, rsrc da ID 1 al manifiesto y 2 al grupo de iconos (IconId: 2 en la ventana).
set -e
cd "$(dirname "$0")/.."
go run github.com/akavel/rsrc@v0.10.2 -manifest windows/alinea.manifest -ico windows/alinea.ico \
  -arch amd64 -o cmd/alinea/rsrc_windows_amd64.syso
echo "Generado cmd/alinea/rsrc_windows_amd64.syso"
