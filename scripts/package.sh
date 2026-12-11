#!/usr/bin/env bash
# Build and stage release artifacts for macOS (arm64 + amd64) and Windows (x64).
# Requires the Wails CLI: go install github.com/wailsapp/wails/v2/cmd/wails@latest
set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="${1:-0.2.0}"
WAILS="${WAILS:-$(go env GOPATH)/bin/wails}"
DIST="build/dist"

if [[ ! -x "$WAILS" ]]; then
  echo "wails CLI not found at $WAILS" >&2
  exit 1
fi

rm -rf "$DIST"
mkdir -p "$DIST"

build_macos() {
  local arch="$1"
  "$WAILS" build -clean -platform "darwin/$arch" -ldflags "-X main.Version=$VERSION"
  mkdir -p "$DIST/macos-$arch"
  ditto build/bin/pyenv-desk.app "$DIST/macos-$arch/pyenv-desk.app"

  local stage="$DIST/.dmg-$arch"
  mkdir -p "$stage"
  ditto "$DIST/macos-$arch/pyenv-desk.app" "$stage/pyenv-desk.app"
  ln -s /Applications "$stage/Applications"
  hdiutil create -quiet -volname "pyenv desk" -srcfolder "$stage" \
    -ov -format UDZO "$DIST/pyenv-desk-$VERSION-macos-$arch.dmg"
  rm -rf "$stage"
}

build_windows() {
  "$WAILS" build -clean -platform windows/amd64 -ldflags "-X main.Version=$VERSION"
  mkdir -p "$DIST/windows-amd64"
  if [[ -f build/bin/pyenv-desk.exe ]]; then
    cp build/bin/pyenv-desk.exe "$DIST/windows-amd64/pyenv-desk.exe"
  else
    cp build/bin/pyenv-desk "$DIST/windows-amd64/pyenv-desk.exe"
  fi
  (cd "$DIST/windows-amd64" && rm -f ../pyenv-desk-"$VERSION"-windows-amd64.zip \
    && zip -qr ../pyenv-desk-"$VERSION"-windows-amd64.zip .)
}

build_macos arm64
build_macos amd64
if [[ "${SKIP_WINDOWS:-0}" != "1" ]]; then
  build_windows
fi

echo
echo "Artifacts in $DIST:"
ls -lh "$DIST"/*.dmg "$DIST"/*.zip 2>/dev/null || true
