#!/usr/bin/env bash
set -euo pipefail

terraform=$1
shift
# The test sandbox symlinks individual files even inside directory artifacts.
cp -RL --parents "$@" "${TEST_TMPDIR:?}/"
TMPDIR=. "$terraform" --chdir "$TEST_TMPDIR/$(dirname "$terraform")" test -no-color
