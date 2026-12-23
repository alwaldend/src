#!/usr/bin/env bash
set -euo pipefail

package=com.alwaldend.spellcheck
adb="${ANDROID_HOME:?Set ANDROID_HOME}/platform-tools/adb"
timeout 120 "$adb" install -r "$1"
timeout 30 "$adb" shell am start -W -n "$package/.MainActivity" | grep 'Status: ok'
# AndroidX initializes the profile installer several seconds after first draw.
initial_pid=$(timeout 10 "$adb" shell pidof "$package")
sleep 8
[[ "$(timeout 10 "$adb" shell pidof "$package")" == "$initial_pid" ]]
for _ in {1..5}; do
    timeout 10 "$adb" shell pidof "$package" >/dev/null
    if screen=$(timeout 15 "$adb" shell '
        file=$(mktemp /data/local/tmp/spellcheck.XXXXXX) || exit 1
        trap "rm -f $file" EXIT
        uiautomator dump "$file" >/dev/null && cat "$file"
    ') && grep -Fq 'text="Spellcheck"' <<<"$screen" &&
        grep -Fq "package=\"$package\"" <<<"$screen"; then
        exit 0
    fi
    sleep 1
done
echo 'Spellcheck launch screen did not appear' >&2
exit 1
