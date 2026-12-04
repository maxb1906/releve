#!/usr/bin/env bash
# Construit releve.exe pour Windows amd64 et arm64 depuis Linux (cross-compilation).
#   scripts/build.sh [version]       ex. scripts/build.sh 1.0.1
#   EOL=1 scripts/build.sh           régénère d'abord la table des fins de vie (réseau au BUILD uniquement)
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-1.0.0}"
LDFLAGS="-X github.com/maxb1906/releve/internal/version.Version=${VERSION}"

if [[ "${EOL:-0}" == "1" ]]; then
  go run ./tools/eolgen -o internal/eol/data.json
  go run ./tools/vulngen -o internal/vuln/data.json
fi

go test ./...
rm -rf dist && mkdir -p dist
for ARCH in amd64 arm64; do
  wails build -platform "windows/${ARCH}" -tags webkit2_41 -trimpath -ldflags "$LDFLAGS"
  D="dist/releve_${VERSION}_windows_${ARCH}"
  mkdir -p "$D" && mv build/bin/releve.exe "$D/" && cp README.md LICENSE "$D/"
  python3 -c "import sys,zipfile; d=sys.argv[1]; z=zipfile.ZipFile(d+'.zip','w',zipfile.ZIP_DEFLATED); [z.write(d+'/'+f,f) for f in ('releve.exe','README.md','LICENSE')]; z.close()" "$D"
done
( cd dist && sha256sum releve_"${VERSION}"_windows_*.zip > SHA256SUMS )
ls -la dist
echo "Pensez à signer les binaires (signtool sign /fd sha256 /tr <horodatage> ...) avant diffusion."
