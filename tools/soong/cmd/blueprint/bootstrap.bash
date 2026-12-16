#!/bin/bash
set -eu

export GOROOT="$PWD/prebuilts/go/linux-x86"
export GOWORK="$PWD/build/soong/go.work"
export GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0
export GOCACHE="$OUT_DIR/go-cache"

mkdir -p "$OUT_DIR/soong"
driver=${0%/*}
"$GOROOT/bin/go" run -buildvcs=false "$driver/doc.go" "$driver/main.go"

tools="$PWD/prebuilts/build-tools/linux-x86"
export LD_LIBRARY_PATH="$tools/lib64"
exec "$tools/bin/ninja" -f "$OUT_DIR/soong/bootstrap.ninja" "$OUT_DIR/host/linux-x86/bin/soong_build"
