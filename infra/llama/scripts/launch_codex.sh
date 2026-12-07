#!/bin/bash
set -eu

if [[ -z "${LLAMA_CODEX_EXPECTED_URL:-}" || "$LLAMA_CODEX_EXPECTED_URL" != "$LLAMA_PROFILE_HTTPS_URL" ]]; then
    echo "The llama rental address changed. Reinstall the Codex profile." >&2
    exit 1
fi

cd -- "$LLAMA_CODEX_WORKING_DIRECTORY"
exec "$LLAMA_CODEX_BINARY" "$@"
