#!/bin/bash
# Construye "Alinea" en ../build/.
# Uso: ./mac/construir.sh   ·   Abrir: open build/Alinea.app   ·   Instalar: ./mac/instalar.sh
# Genera también build/windows/alinea.exe y, con makensis, el instalador de Windows.
set -e
DIR="$(cd "$(dirname "$0")" && pwd)"
RAIZ="$DIR/.."
OUT="$RAIZ/build"
APP="$OUT/Alinea.app"
VERSION="$(tr -d ' \n' < "$RAIZ/VERSION")"   # número de versión: archivo VERSION
LDFLAGS="-s -w -X main.Version=$VERSION"

# 1) Núcleo Go: universal (Apple Silicon + Intel) y Windows
mkdir -p "$OUT/nucleo" "$OUT/windows"
"$RAIZ/nucleo/windows/generar-recursos.sh" >/dev/null   # icono, manifiesto y versión del .exe
( cd "$RAIZ/nucleo"
  GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/nucleo/alinea-arm64" ./cmd/alinea
  GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/nucleo/alinea-amd64" ./cmd/alinea
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/windows/alinea.exe" ./cmd/alinea )
lipo -create -output "$OUT/nucleo/alinea-nucleo" "$OUT/nucleo/alinea-arm64" "$OUT/nucleo/alinea-amd64"

# 2) App Mac
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$DIR/Info.plist" "$APP/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $VERSION" -c "Set :CFBundleVersion $VERSION" "$APP/Contents/Info.plist"
cp "$DIR/icono.svg" "$DIR/app.icns" "$DIR/icon_1024.png" "$APP/Contents/Resources/"
# Textos de los permisos en inglés y en español (Info.plist trae los españoles por si acaso). Las
# carpetas ca, gl y eu llevan los españoles: así esos sistemas ven la ventana en español y la
# interfaz recibe su idioma (regla de docs/TRADUCCION.md).
for L in en es ca gl eu; do
  mkdir -p "$APP/Contents/Resources/$L.lproj"
  ORIGEN=es; [ "$L" = en ] && ORIGEN=en
  cp "$DIR/$ORIGEN.lproj/InfoPlist.strings" "$APP/Contents/Resources/$L.lproj/"
done
cp "$OUT/nucleo/alinea-nucleo" "$APP/Contents/MacOS/alinea-nucleo"
# Ventana universal (Apple Silicon e Intel) desde macOS 13, el mínimo del núcleo Go. Sin -target,
# swiftc compila solo para este Mac y su versión de macOS, y la app no abre en Macs más antiguos.
for ARQ in arm64 x86_64; do
  swiftc "$DIR/main.swift" -O -target "$ARQ-apple-macos13" -o "$OUT/nucleo/Alinea-$ARQ" \
    -framework Cocoa -framework WebKit -framework CoreLocation -framework CoreWLAN
done
lipo -create -output "$APP/Contents/MacOS/Alinea" "$OUT/nucleo/Alinea-arm64" "$OUT/nucleo/Alinea-x86_64"

# 3) Firma: certificado propio gratuito «Alinea» si existe (mac/crear-certificado.sh);
#    si no, ad-hoc (cada reconstrucción vuelve a pedir el permiso de Red local).
IDENTIDAD="-"
if security find-identity -p codesigning 2>/dev/null | grep -q "\"Alinea\""; then IDENTIDAD="Alinea"; fi
codesign --force -s "$IDENTIDAD" "$APP/Contents/MacOS/alinea-nucleo"
codesign --force --deep -s "$IDENTIDAD" "$APP"
echo "Construida: $APP (firma: $IDENTIDAD)"
echo "Windows:    $OUT/windows/alinea.exe"

# 4) Instalador de Windows (NSIS; en el Mac: brew install makensis)
if command -v makensis >/dev/null; then
  ( cd "$RAIZ/nucleo/windows" && makensis -V2 -DVERSION="$VERSION" -DEXE="$OUT/windows/alinea.exe" \
      -DSALIDA="$OUT/windows/Alinea-Instalador.exe" instalador.nsi >/dev/null )
  echo "Instalador: $OUT/windows/Alinea-Instalador.exe"
else
  echo "(sin makensis: no se genera el instalador de Windows)"
fi
