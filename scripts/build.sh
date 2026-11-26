#!/usr/bin/env bash
# Construit releve.exe pour Windows amd64 et arm64 depuis Linux (cross-compilation).
#   scripts/build.sh [version]       ex. scripts/build.sh 1.0.1
#   EOL=1 scripts/build.sh           régénère d'abord la table des fins de vie (réseau au BUILD uniquement)
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-1.0.0}"
LDFLAGS="-X releve/internal/version.Version=${VERSION}"

if [[ "${EOL:-0}" == "1" ]]; then
  go run ./tools/eolgen -o internal/eol/data.json
fi

go test ./...
mkdir -p dist
wails build -platform windows/amd64 -tags webkit2_41 -trimpath -ldflags "$LDFLAGS" -clean
mv build/bin/releve.exe "dist/releve-${VERSION}-windows-amd64.exe"
wails build -platform windows/arm64 -tags webkit2_41 -trimpath -ldflags "$LDFLAGS" -s
mv build/bin/releve.exe "dist/releve-${VERSION}-windows-arm64.exe"
( cd dist && sha256sum releve-"${VERSION}"-windows-*.exe > "releve-${VERSION}.sha256" )
ls -la dist
echo "Pensez à signer les binaires (signtool sign /fd sha256 /tr <horodatage> ...) avant diffusion."
