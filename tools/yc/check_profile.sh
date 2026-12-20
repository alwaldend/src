#!/usr/bin/env bash
set -euo pipefail

export TMPDIR="$TEST_TMPDIR/profiles" HOME="$TEST_TMPDIR/caller"
mkdir -p "$TMPDIR" "$HOME"
run_yc() {
    "$1" "$2" config get "$3"
}
[[ $(run_yc "$@" folder-id) == test-folder ]]
[[ $(run_yc "$@" cloud-id) == test-cloud ]]
if run_yc "$@" unknown-property; then
    exit 1
fi
if YC_SERVICE_ACCOUNT_KEY_FILE="$HOME/missing" run_yc "$@" folder-id; then
    exit 1
fi
[[ -z $(find "$TMPDIR" "$HOME" -mindepth 1 -print -quit) ]]
