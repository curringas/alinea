#!/bin/bash
# Publica la web de Alinea (landing + catálogo firmado) en https://alinea.palabrea.com
#
#   ./scripts/publicar-web.sh                 landing + catálogo (valida, prueba y firma)
#   ./scripts/publicar-web.sh --descargas     además sube la app de Mac (zip) y Windows (exe)
#   ./scripts/publicar-web.sh --descargas --windows-github
#                                             Windows compilado (y firmado) en GitHub Actions
#                                             (.github/workflows/windows.yml) para este commit
#   ./scripts/publicar-web.sh --android       además sube el APK de Android (beta), compilado y
#                                             firmado en GitHub Actions (.github/workflows/movil.yml)
#                                             para este commit, o el local de build/android
#
# Destino: variable ALINEA_WEB_DESTINO (usuario@host:/ruta/web/), o scripts/publicar.local.sh
# (no versionado) que la define.
# La clave privada del catálogo nunca sale del Mac: solo se sube la firma.
set -e
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
[ -z "$ALINEA_WEB_DESTINO" ] && [ -f "$RAIZ/scripts/publicar.local.sh" ] && source "$RAIZ/scripts/publicar.local.sh"
DESTINO="${ALINEA_WEB_DESTINO:?Define ALINEA_WEB_DESTINO o crea scripts/publicar.local.sh}"
STAGE="$RAIZ/build/web-publica"
DESCARGAS=0; WINDOWS_GH=0; ANDROID=0
for a in "$@"; do
  case "$a" in
    --descargas) DESCARGAS=1 ;;
    --windows-github) WINDOWS_GH=1 ;;
    --android) ANDROID=1 ;;
    *) echo "Opción desconocida: $a"; exit 2 ;;
  esac
done
V="$(tr -d ' \n' < "$RAIZ/VERSION")"
if [ $DESCARGAS = 1 ] && [ ! -f "$RAIZ/docs/versiones/v$V.md" ]; then
  echo "Faltan las notas de la versión: escribe docs/versiones/v$V.md antes de publicarla."; exit 1
fi

echo "1) Pruebas del núcleo y del catálogo"
"$RAIZ/nucleo/probar.sh" >/dev/null

echo "2) Firmar el catálogo"
rm -rf "$STAGE"; mkdir -p "$STAGE/catalogo" "$STAGE/descargas"
cp -R "$RAIZ/web-publica/." "$STAGE/"
cp "$RAIZ/nucleo/internal/catalogo/catalogo.json" "$STAGE/catalogo/catalogo.json"
( cd "$RAIZ/nucleo" && go run ./cmd/alinea-catalogo firmar "$STAGE/catalogo/catalogo.json" >/dev/null )
python3 "$RAIZ/scripts/preparar-web.py" "$STAGE" "$STAGE/catalogo/catalogo.json" \
  "$(tr -d ' \n' < "$RAIZ/VERSION")" "$(date +%Y-%m-%d)"   # tabla de marcas, llms.txt, sitemap

echo "3) Descargas"
VERSION="$(tr -d ' \n' < "$RAIZ/VERSION")"   # la app compara este número para avisar de versión nueva
if [ $DESCARGAS = 1 ]; then
  PUBLICADA="$(curl -s https://alinea.palabrea.com/descargas/version.json | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')"
  [ "$PUBLICADA" = "$VERSION" ] && echo "  Aviso: la web ya tiene la versión $VERSION; sube el número en VERSION para que las apps instaladas avisen de la nueva."
fi
FALTAN='["Alinea-Mac.zip","Alinea-Windows.zip","Alinea-Instalador.exe"]'
if [ $DESCARGAS = 1 ]; then
  "$RAIZ/mac/construir.sh" >/dev/null
  if [ $WINDOWS_GH = 1 ]; then   # sustituir los de Windows por los de GitHub (firmados si hay SignPath)
    SHA="$(git -C "$RAIZ" rev-parse HEAD)"
    RUN="$(gh run list --workflow windows.yml --commit "$SHA" --status success --json databaseId -q '.[0].databaseId')"
    [ -n "$RUN" ] || { echo "No hay compilación de Windows terminada en GitHub para $SHA (¿falta aprobar la firma?)"; exit 1; }
    T="$(mktemp -d)"; gh run download "$RUN" -n alinea-windows -D "$T"
    cp "$T/exe/Alinea.exe" "$RAIZ/build/windows/alinea.exe"
    cp "$T/instalador/Alinea-Instalador.exe" "$RAIZ/build/windows/Alinea-Instalador.exe"
    rm -rf "$T"
    echo "  Windows: compilación de GitHub $RUN"
  fi
  ( cd "$RAIZ/build" && rm -f "$STAGE/descargas/Alinea-Mac.zip" &&
    ditto -c -k --norsrc --noextattr --noqtn --keepParent "Alinea.app" "$STAGE/descargas/Alinea-Mac.zip" )
  # Windows en .zip (los navegadores insisten menos que con un .exe suelto); dentro, Alinea.exe
  T="$(mktemp -d)"; cp "$RAIZ/build/windows/alinea.exe" "$T/Alinea.exe"
  ( cd "$T" && zip -q -X "$STAGE/descargas/Alinea-Windows.zip" Alinea.exe ); rm -rf "$T"
  cp "$RAIZ/build/windows/Alinea-Instalador.exe" "$STAGE/descargas/Alinea-Instalador.exe"   # instalador (NSIS)
  # Actualizar con un clic: versión y huella de cada descarga, firmado con la clave del catálogo.
  huella() { shasum -a 256 "$1" | cut -d' ' -f1; }
  tam() { stat -f%z "$1"; }
  M="$STAGE/descargas/Alinea-Mac.zip"; W="$STAGE/descargas/Alinea-Instalador.exe"
  printf '{"version":"%s","fecha":"%s","sistemas":{"darwin":{"archivo":"Alinea-Mac.zip","sha256":"%s","tam":%s},"windows":{"archivo":"Alinea-Instalador.exe","sha256":"%s","tam":%s}}}\n' \
    "$VERSION" "$(date +%Y-%m-%d)" "$(huella "$M")" "$(tam "$M")" "$(huella "$W")" "$(tam "$W")" > "$STAGE/descargas/actualizacion.json"
  ( cd "$RAIZ/nucleo" && go run ./cmd/alinea-catalogo firmar-archivo "$STAGE/descargas/actualizacion.json" >/dev/null )
  FALTAN='[]'
  RSYNC_DESC=()
else
  # Sin --descargas no se toca nada de descargas/: ni los archivos ni version.json (si no, las apps
  # verían una versión nueva que aún no se puede descargar).
  RSYNC_DESC=(--exclude 'descargas/Alinea-*' --exclude 'descargas/actualizacion.json*' --exclude 'descargas/version.json')
fi
[ $DESCARGAS = 1 ] && printf '{"version":"%s","fecha":"%s","faltan":%s}\n' "$VERSION" "$(date +%Y-%m-%d)" "$FALTAN" > "$STAGE/descargas/version.json"

# App de Android (beta): APK firmado. Va aparte de las versiones de ordenador (no entra en
# version.json ni en la actualización con un clic: Android avisa e instala encima).
if [ $ANDROID = 1 ]; then
  SHA="$(git -C "$RAIZ" rev-parse HEAD)"
  RUN="$(gh run list --workflow movil.yml --commit "$SHA" --status success --json databaseId -q '.[0].databaseId' 2>/dev/null || true)"
  T="$(mktemp -d)"
  if [ -n "$RUN" ] && timeout 180 gh run download "$RUN" -n alinea-android -D "$T" && ls "$T"/Alinea-*.apk >/dev/null 2>&1; then
    cp "$T"/Alinea-*.apk "$STAGE/descargas/Alinea-Android.apk"; rm -rf "$T"
    echo "  Android: compilación de GitHub $RUN"
  elif [ -n "$RUN" ] && rm -rf "$T" && echo "  Android: no se pudo descargar de GitHub; uso el APK local" && [ -f "$RAIZ/build/android/Alinea-$VERSION.apk" ]; then
    cp "$RAIZ/build/android/Alinea-$VERSION.apk" "$STAGE/descargas/Alinea-Android.apk"
    echo "  Android: APK local (build/android)"
  elif [ -f "$RAIZ/build/android/Alinea-$VERSION.apk" ]; then
    cp "$RAIZ/build/android/Alinea-$VERSION.apk" "$STAGE/descargas/Alinea-Android.apk"
    echo "  Android: APK local (build/android)"
  else
    echo "No hay APK: espera a GitHub Actions (movil.yml) o ejecuta ./movil/construir.sh android"; exit 1
  fi
  RSYNC_DESC=(--include 'descargas/Alinea-Android.apk' "${RSYNC_DESC[@]}")
else
  RSYNC_DESC=(--filter 'P descargas/Alinea-Android.apk' "${RSYNC_DESC[@]}")   # no borrar el publicado
fi

chmod -R u=rwX,go=rX "$STAGE"
echo "4) Subir a $DESTINO"
# Proteger lo que crea el panel de hosting en la raíz web (páginas de error, estadísticas, etc.)
PROTEGER=(--filter 'P error/' --filter 'P stats/' --filter 'P favicon.ico' --filter 'P robots.txt' --filter 'P standard_index.html' --filter 'P .well-known/')
rsync -rlvz --delete "${PROTEGER[@]}" "${RSYNC_DESC[@]}" "$STAGE/" "$DESTINO"
echo "Publicado: https://alinea.palabrea.com/"

# Tareas del servidor (fuera de la web): recuento diario de descargas e informe mensual de uso por
# correo. Se suben a private/scripts/ y se deja el crontab con sus tres líneas (marcadas «# alinea»).
HOST="${DESTINO%%:*}"; SITIO="$(dirname "${DESTINO#*:}")"
rsync -rlz "$RAIZ/servidor/" "$HOST:$SITIO/private/scripts/"
ssh "$HOST" "chmod 700 $SITIO/private/scripts && chmod 600 $SITIO/private/scripts/*; { crontab -l 2>/dev/null | grep -v '# alinea'; \
  echo '30 0 * * * php $SITIO/private/scripts/contar-descargas.php >/dev/null 2>&1 # alinea'; \
  echo '0 8 1 * * php $SITIO/private/scripts/informe-mensual.php >/dev/null 2>&1 # alinea'; \
  echo '15 1 * * * php $SITIO/private/scripts/caducar.php >/dev/null 2>&1 # alinea'; } | crontab -"
echo "  Tareas del servidor al día (descargas diarias, informe mensual, borrado de lo caducado)"
# Avisar a los buscadores con IndexNow (Bing, Yandex…). La clave es pública: es el archivo web-publica/05510a9b9c4869a4404ef6cafa26e5b8.txt.
curl -s -o /dev/null -X POST https://api.indexnow.org/indexnow -H 'Content-Type: application/json; charset=utf-8' \
  -d '{"host":"alinea.palabrea.com","key":"05510a9b9c4869a4404ef6cafa26e5b8","urlList":["https://alinea.palabrea.com/","https://alinea.palabrea.com/en/","https://alinea.palabrea.com/llms.txt"]}' \
  && echo "  Buscadores avisados (IndexNow)" || true

# 5) Con --descargas, la misma versión como Release en GitHub (si existe gh y aún no está creada)
if [ $DESCARGAS = 1 ] && command -v gh >/dev/null && git -C "$RAIZ" remote get-url origin 2>/dev/null | grep -q github.com; then
  if gh release view "v$VERSION" >/dev/null 2>&1; then
    echo "La Release v$VERSION ya existe en GitHub: no la toco."
  else
    git -C "$RAIZ" tag -f "v$VERSION" >/dev/null && git -C "$RAIZ" push -q -f origin "v$VERSION"
    NOTAS="$RAIZ/docs/versiones/v$VERSION.md"
    [ -f "$NOTAS" ] || NOTAS=/dev/null
    APK=(); [ -f "$STAGE/descargas/Alinea-Android.apk" ] && APK=("$STAGE/descargas/Alinea-Android.apk")
    gh release create "v$VERSION" "$STAGE/descargas/Alinea-Instalador.exe" "$STAGE/descargas/Alinea-Windows.zip" "$STAGE/descargas/Alinea-Mac.zip" "${APK[@]}" \
      --title "Alinea $VERSION (beta)" --notes-file "$NOTAS" --prerelease >/dev/null
    echo "Release v$VERSION creada en GitHub."
  fi
fi
