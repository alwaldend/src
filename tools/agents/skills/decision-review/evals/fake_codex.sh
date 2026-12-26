#!/usr/bin/env bash
set -euo pipefail

# The live profile serializes subject and judge calls in separate homes.
test "$1" = exec
input="$(cat)"
request="${CODEX_HOME%/*}/request"
case "$CODEX_HOME" in
*/subject_codex)
    test -n "$input"
    printf '%s' "$input" >"$request"
    answer='offline answer'
    ;;
*/judge_codex)
    test -s "$request"
    if [[ "$input" != *"$(cat "$request")"* || "$input" != *"offline answer"* ]]; then
        echo >&2 "Judge did not receive the original request and answer"
        exit 1
    fi
    answer='{\"reason\":\"received context\",\"pass\":true,\"score\":1}'
    ;;
*) exit 1 ;;
esac
cat <<EOF
{"type":"thread.started","thread_id":"offline"}
{"type":"turn.started"}
{"type":"item.completed","item":{"type":"agent_message","id":"message","text":"$answer"}}
{"type":"turn.completed","usage":{"input_tokens":2,"cached_input_tokens":0,"output_tokens":2}}
EOF
