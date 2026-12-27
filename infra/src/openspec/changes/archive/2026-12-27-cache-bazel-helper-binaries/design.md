## Context

The previous location shared a directory with standalone shell commands.

## Decisions

Put the Bazel helper binaries in ~/.cache/alwaldend/tools. Preserve the existing standalone AL shell installation.

## Risks / Trade-offs

Clearing the cache makes Bazel fall back to source. Verify the change offline
without modifying a live installation.

## Verification

The installer regression test first failed on the missing cache option. It now
checks the default cache, shell installation, atomic refresh and explicit override.
With a temporary home the three cache targets populated only the cache. An
existing shell command remained intact. The separate AL shell installer still
worked. An absolute LOCAL_TOOL_DIR controlled both reads and writes, including
a path containing spaces, a quote and a dollar sign. The wrapper reached login
help with all helpers cached and with one removed. No authentication ran.
