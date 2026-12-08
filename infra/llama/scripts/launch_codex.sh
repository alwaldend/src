#!/bin/bash
set -eu

if [[ -z "${LLAMA_CODEX_EXPECTED_URL:-}" || "$LLAMA_CODEX_EXPECTED_URL" != "$LLAMA_PROFILE_HTTPS_URL" ]]; then
    echo "The llama rental address changed. Reinstall the Codex profile." >&2
    exit 1
fi

cd -- "$LLAMA_CODEX_WORKING_DIRECTORY"
# Bazel run exports the BUILD_* variables for its launched binary. They
# describe the build workspace rather than the Codex session, and a stale
# value can select another worktree for the session and its shells.
unset BUILD_WORKSPACE_DIRECTORY BUILD_EXECROOT BUILD_WORKING_DIRECTORY BUILD_ID
exec "$LLAMA_CODEX_BINARY" "$@"
