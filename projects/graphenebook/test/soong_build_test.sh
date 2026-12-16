#!/bin/bash
set -euo pipefail

# Startup runs the linked plugins' initializers before flag parsing.
"$1" -help >"$TEST_TMPDIR/help" 2>&1
grep -q ' -soong_variables ' "$TEST_TMPDIR/help"
grep -q ' -soong_docs ' "$TEST_TMPDIR/help"

# Check the linked Go symbols for plugins from both the core and other projects.
for plugin in cc java aidl hidl xsdc; do
    LC_ALL=C grep -aFq "android/soong/$plugin.init" "$1"
done
