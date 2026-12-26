#!/usr/bin/env bash
set -euo pipefail

# Exercise the real evaluation launcher and judge template without a login.
export CODEX_HOME="${TEST_TMPDIR:?}/fixture"
export CODEX_PATH_OVERRIDE="$PWD/$2"
mkdir -p "$CODEX_HOME"
echo '{}' >"$CODEX_HOME/auth.json"
"$1"
