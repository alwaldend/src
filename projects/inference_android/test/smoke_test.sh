#!/usr/bin/env bash
set -euo pipefail

package=com.alwaldend.src.projects.llama_android
adb="${ANDROID_HOME:?Set ANDROID_HOME}/platform-tools/adb"
timeout 120 "$adb" install -r "$1"
timeout 30 "$adb" shell am start -W -n "$package/.MainActivity" | grep 'Status: ok'
for _ in {1..5}; do
    timeout 10 "$adb" shell pidof "$package" >/dev/null
    if screen=$(timeout 15 "$adb" shell '
        file=$(mktemp /data/local/tmp/inference.XXXXXX) || exit 1
        trap "rm -f $file" EXIT
        uiautomator dump "$file" >/dev/null && cat "$file"
    ') && grep -Fq 'text="Inference Android"' <<<"$screen" &&
        grep -Fq "package=\"$package\"" <<<"$screen"; then
        exit 0
    fi
    sleep 1
done
echo 'Inference Android launch screen did not appear' >&2
exit 1
