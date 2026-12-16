#!/bin/bash
# Exercise the release commands without starting the platform build.
set -euo pipefail

for executable in "$@"; do
    ln -s "$PWD/$executable" "$TEST_TMPDIR/${executable##*/}"
done
cd "$TEST_TMPDIR"
./mk2rbc -help >mk2rbc.log 2>&1
grep -q "Usage: mk2rbc" mk2rbc.log
./release-config -help >release.log 2>&1
grep -q "Usage of .*release-config" release.log
# The Android UI prints its build options and exits with status 1 for help.
status=0
./soong_ui --build-mode --help >ui.log 2>&1 || status=$?
[[ "$status" == 1 ]]
grep -q -- '--build-mode --dir=' ui.log
echo 'variables_to_export_to_make = {"ANSWER": 6 * 7}' >probe.scl
./rbcrun --mode=make probe.scl >probe.mk
grep -Fxq 'ANSWER :=$= 42' probe.mk
