#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist/release"

VERSION="dev"
if [ -f "${ROOT_DIR}/VERSION" ]; then
  VERSION="$(tr -d '[:space:]' < "${ROOT_DIR}/VERSION")"
fi

rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}"

TARGETS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
)

echo "Building standalone GoVex CLI binaries v${VERSION} (with embedded SDK)..."
for target in "${TARGETS[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  EXT=""
  if [ "${GOOS}" = "windows" ]; then
    EXT=".exe"
  fi
  OUT_BIN="${OUT_DIR}/govex-${GOOS}-${GOARCH}${EXT}"
  echo "  -> ${GOOS}/${GOARCH}"
  CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags="-s -w -X main.Version=${VERSION}" -o "${OUT_BIN}" "${ROOT_DIR}/cmd/govex"
done

if [ -f "${ROOT_DIR}/pkg/extensions/vscode/govex_ext.vsix" ]; then
  cp "${ROOT_DIR}/pkg/extensions/vscode/govex_ext.vsix" "${OUT_DIR}/govex_ext.vsix"
fi

(
  cd "${OUT_DIR}"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum govex-* > checksums.txt
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 govex-* > checksums.txt
  fi
)

echo ""
echo "Release artifacts ready in ${OUT_DIR}:"
ls -lh "${OUT_DIR}"
