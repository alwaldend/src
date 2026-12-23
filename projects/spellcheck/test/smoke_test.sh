#!/usr/bin/env bash
set -euo pipefail

package=com.alwaldend.spellcheck
adb="${ANDROID_HOME:?Set ANDROID_HOME}/platform-tools/adb"
dump_screen() {
    timeout 15 "$adb" shell '
        file=$(mktemp /data/local/tmp/spellcheck.XXXXXX) || exit 1
        trap "rm -f $file" EXIT
        uiautomator dump "$file" >/dev/null && cat "$file"
    '
}

timeout 120 "$adb" install -r "$1"
timeout 30 "$adb" shell am start -W -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -n "$package/.MainActivity" | grep 'Status: ok'
# AndroidX initializes the profile installer several seconds after first draw.
initial_pid=$(timeout 10 "$adb" shell pidof "$package")
sleep 8
[[ "$(timeout 10 "$adb" shell pidof "$package")" == "$initial_pid" ]]
ready=false
for _ in {1..5}; do
    timeout 10 "$adb" shell pidof "$package" >/dev/null
    if screen=$(dump_screen) && grep -Fq 'text="Spellcheck"' <<<"$screen" &&
        grep -Fq 'content-desc="Text to check"' <<<"$screen" &&
        grep -Fq 'text="Spellchecked"' <<<"$screen" &&
        grep -Eq 'class="android.widget.EditText"[^>]* focused="true"' <<<"$screen" &&
        grep -Fq 'content-desc="Paste text"' <<<"$screen" &&
        ! grep -Fq 'text="Your text"' <<<"$screen" &&
        grep -Fq "package=\"$package\"" <<<"$screen"; then
        if [[ "${SPELLCHECK_EXPECT_IME:-0}" == 1 ]]; then
            timeout 10 "$adb" shell dumpsys input_method | grep -F "mInputShown=true" >/dev/null
        fi
        ready=true
        break
    fi
    sleep 1
done
if [[ $ready != true ]]; then
    echo 'Spellcheck editor did not appear' >&2
    exit 1
fi

timeout 120 "$adb" install -r "$2"
caller="$package.test/.SelectionCaller"
count_editors() {
    timeout 10 "$adb" shell dumpsys activity activities |
        grep -cE 'Hist +#0: .*com[.]alwaldend[.]spellcheck/[.]MainActivity t'
}

initial=$(count_editors)
timeout 30 "$adb" shell am start -W -S -n "$caller" --es action Spellcheck --ez readonly false | grep 'Status: ok'
dump_screen | grep -F 'text="Selection passed"' >/dev/null
[[ $(count_editors) == "$initial" ]]

expect_draft() {
    local before
    before=$(count_editors)
    timeout 30 "$adb" shell am start -W -S -n "$caller" --es action "$@" | grep 'Status: ok'
    for _ in {1..5}; do
        if screen=$(dump_screen) && grep -Fq 'content-desc="Copy spellchecked text"' <<<"$screen" &&
            [[ $(grep -oF 'text="  Mispeld text.&#10;"' <<<"$screen" | wc -l) == 2 ]] &&
            [[ $(count_editors) == "$((before + 1))" ]]; then
            return 0
        fi
        sleep 1
    done
    echo "$1 did not populate both fields in a new task" >&2
    return 1
}

expect_draft Spellcheck --ez readonly true
if timeout 10 "$adb" shell dumpsys input_method | grep -F "mInputShown=true" >/dev/null; then
    timeout 10 "$adb" shell input keyevent BACK
    sleep 1
fi
timeout 10 "$adb" shell input keyevent BACK
dump_screen | grep -F 'text="Selection passed"' >/dev/null
expect_draft Spellcheck
expect_draft 'Open\ Spellcheck' --ez readonly false
expect_draft 'Open\ Spellcheck' --ez readonly true
