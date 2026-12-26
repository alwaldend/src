#!/usr/bin/env bash
set -euo pipefail

test "$1" = exec
test "$(cat)" = "offline probe"
cat <<'JSON'
{"type":"thread.started","thread_id":"offline"}
{"type":"turn.started"}
{"type":"item.completed","item":{"type":"agent_message","id":"message","text":"offline response"}}
{"type":"turn.completed","usage":{"input_tokens":2,"cached_input_tokens":0,"output_tokens":2}}
JSON
