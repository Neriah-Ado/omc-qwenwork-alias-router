#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
VERSION="$(python3 "${ROOT}/.github/scripts/release_metadata.py")"
mkdir -p "${ROOT}/build"
(
  cd "${ROOT}/go"
  CGO_ENABLED=1 go build -trimpath -buildmode=c-shared \
    -ldflags "-s -w -X main.pluginVersion=${VERSION}" \
    -o "../build/omc-qwenwork-alias-router.so" .
)
rm -f "${ROOT}/build/omc-qwenwork-alias-router.h"
python3 "${ROOT}/.github/scripts/smoke-native.py" \
  --library "${ROOT}/build/omc-qwenwork-alias-router.so" \
  --version "${VERSION}"
