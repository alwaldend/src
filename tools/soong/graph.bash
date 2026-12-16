#!/bin/bash
set -euo pipefail

# Keep the original Ninja files intact for Soong's incremental rebuilds.
snapshot=$OUT_DIR
export OUT_DIR="$snapshot/android"
export SOONG_NINJA=ninja
export GOWORK=off GO111MODULE=off GOTOOLCHAIN=local
build/soong/soong_ui.bash --build-mode --all-modules "--dir=$PWD" \
    --skip-ninja --no-soong-only --skip-soong-tests

# Ninja resolves subninja paths from the working directory. Rebase the
# private directory so the snapshot can be inspected after worker exit.
mkdir -p "$snapshot/out/soong"
pattern=$(printf '%s' "$OUT_DIR" | sed 's/[][\\.^$*|]/\\&/g')
for file in "$@"; do
    LC_ALL=C sed "s|$pattern|out|g" "$OUT_DIR/$file" >"$snapshot/out/$file"
done
