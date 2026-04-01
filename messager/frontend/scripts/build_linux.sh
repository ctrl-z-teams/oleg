#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT_DIR/bin"
mkdir -p "$OUT_DIR"

CGO_ENABLED=${CGO_ENABLED:-0}
GOFLAGS=${GOFLAGS:-""}
LDFLAGS=${LDFLAGS:-"-s -w"}

cd "$ROOT_DIR"
go build $GOFLAGS -trimpath -ldflags "$LDFLAGS" -o "$OUT_DIR/z-messenger" ./cmd/app

echo "Built: $OUT_DIR/z-messenger"
