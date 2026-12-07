#!/bin/bash
# Construye Alinea e instala (o actualiza) /Applications/Alinea.app en este Mac.
# Si hay una Alinea anterior, la mueve a la Papelera (o a build/anteriores/ si no se puede).
set -e
DIR="$(cd "$(dirname "$0")" && pwd)"
"$DIR/construir.sh" >/dev/null
DEST="/Applications/Alinea.app"
osascript -e 'tell application id "es.alinea.app" to quit' >/dev/null 2>&1 || true
osascript -e 'tell application id "local.miredlocal.alinea" to quit' >/dev/null 2>&1 || true
sleep 1
if [ -d "$DEST" ]; then
  ANT="$(defaults read "$DEST/Contents/Info" CFBundleIdentifier 2>/dev/null || echo desconocida)"
  COPIA="$HOME/.Trash/Alinea anterior $(date +%Y%m%d-%H%M%S).app"
  if ! mv "$DEST" "$COPIA" 2>/dev/null; then
    COPIA="$DIR/../build/anteriores/Alinea $(date +%Y%m%d-%H%M%S).app"
    mkdir -p "$(dirname "$COPIA")"; mv "$DEST" "$COPIA"
  fi
  echo "Alinea anterior ($ANT) guardada en: $COPIA"
fi
ditto "$DIR/../build/Alinea.app" "$DEST"
echo "Instalada: $DEST"
