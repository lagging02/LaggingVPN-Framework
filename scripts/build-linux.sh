#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist/linux"
mkdir -p "$DIST"

echo "1. Testing Go core & daemon..."
(cd "$ROOT/core" && go test ./...)
(cd "$ROOT/daemon" && go test ./...)

echo "2. Building lagging-vpnd (-trimpath -buildvcs=false)..."
(cd "$ROOT/daemon" && go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$DIST/lagging-vpnd" .)

echo "3. Building LaggingVPN (Wails v2, -trimpath -buildvcs=false)..."
(cd "$ROOT/desktop" && GOFLAGS="-buildvcs=false" wails build -trimpath -o "LaggingVPN" && cp build/bin/LaggingVPN "$DIST/LaggingVPN")

echo "Done! Output in $DIST (ensure sing-box is in PATH or alongside lagging-vpnd)."
