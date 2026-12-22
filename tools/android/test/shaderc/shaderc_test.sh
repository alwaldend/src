#!/usr/bin/env bash
set -euo pipefail

readelf -h "$1" >"$TEST_TMPDIR/headers"
grep -q 'Machine:.*AArch64' "$TEST_TMPDIR/headers"
if grep 'Machine:' "$TEST_TMPDIR/headers" | grep -v AArch64; then exit 1; fi
nm -g --defined-only "$1" | grep -w shaderc_compile_into_spv
