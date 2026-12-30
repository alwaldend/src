#!/usr/bin/env bash
set -euo pipefail

terraform=$1
shift
# Kustomize rejects runfile symlinks that resolve outside the fixture.
fixture="${TEST_TMPDIR:?}/fixture"
mkdir -p "$fixture"
cp -L "$@" "$fixture/"

# Keep the provider's Unix socket path short inside the fixture.
TMPDIR=. "$terraform" --chdir "$fixture" test -no-color
