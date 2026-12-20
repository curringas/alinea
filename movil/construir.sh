#!/bin/bash
# Construye las apps del móvil.
#
#   ./movil/construir.sh android        núcleo (nucleo.aar) + APK y AAB (firmados si hay firma)
#   ./movil/construir.sh ios            núcleo (Nucleo.xcframework) + proyecto de Xcode
#   ./movil/construir.sh nucleo-android solo el núcleo para Android
#   ./movil/construir.sh nucleo-ios     solo el núcleo para iOS
#
# Necesita Go y gomobile (go install golang.org/x/mobile/cmd/gomobile@latest y gobind); para
# Android, el SDK y el NDK (ANDROID_HOME, ANDROID_NDK_HOME) y Java 17; para iOS, Xcode y xcodegen.
# Lo mismo hace GitHub Actions (.github/workflows/movil.yml). Guía: docs/MOVIL.md.
set -euo pipefail
cd "$(dirname "$0")"
MOVIL=$(pwd)
VERSION=$(tr -d '[:space:]' < ../VERSION)
export PATH="$PATH:$(go env GOPATH)/bin"
: "${ANDROID_HOME:=$HOME/Library/Android/sdk}"
export ANDROID_HOME
if [ -z "${ANDROID_NDK_HOME:-}" ] && [ -d "$ANDROID_HOME/ndk" ]; then
  ANDROID_NDK_HOME="$ANDROID_HOME/ndk/$(ls "$ANDROID_HOME/ndk" | sort -V | tail -1)"
fi
export ANDROID_NDK_HOME

nucleo_android() {
  echo "== Núcleo para Android (gomobile)"
  mkdir -p "$MOVIL/android/app/libs"
  cd "$MOVIL/nucleo"
  gomobile bind -target=android/arm64,android/arm,android/amd64 -androidapi 26 -javapkg es.alinea \
    -ldflags "-s -w" -trimpath -o "$MOVIL/android/app/libs/nucleo.aar" .
  rm -f "$MOVIL/android/app/libs/nucleo-sources.jar"
}

nucleo_ios() {
  echo "== Núcleo para iOS (gomobile)"
  cd "$MOVIL/nucleo"
  gomobile bind -target=ios,iossimulator -iosversion 16.0 -prefix AL \
    -ldflags "-s -w" -trimpath -o "$MOVIL/ios/Nucleo.xcframework" .
}

android() {
  [ -f "$MOVIL/android/app/libs/nucleo.aar" ] || nucleo_android
  echo "== App de Android $VERSION"
  cd "$MOVIL/android"
  ./gradlew --no-daemon -q assembleRelease bundleRelease </dev/null
  mkdir -p "$MOVIL/../build/android"
  cp app/build/outputs/apk/release/app-release*.apk "$MOVIL/../build/android/Alinea-$VERSION.apk"
  cp app/build/outputs/bundle/release/app-release.aab "$MOVIL/../build/android/Alinea-$VERSION.aab"
  ls -la "$MOVIL/../build/android"
}

ios() {
  [ -d "$MOVIL/ios/Nucleo.xcframework" ] || nucleo_ios
  echo "== Proyecto de Xcode (xcodegen)"
  cd "$MOVIL/ios"
  sed -i.bak "s/MARKETING_VERSION: .*/MARKETING_VERSION: \"$VERSION\"/" project.yml && rm -f project.yml.bak
  xcodegen generate --quiet
  echo "Abre movil/ios/Alinea.xcodeproj en Xcode (o deja que lo compile GitHub Actions)."
}

case "${1:-android}" in
  android) nucleo_android; android ;;
  ios) nucleo_ios; ios ;;
  nucleo-android) nucleo_android ;;
  nucleo-ios) nucleo_ios ;;
  *) echo "uso: $0 android|ios|nucleo-android|nucleo-ios" >&2; exit 2 ;;
esac
