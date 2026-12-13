## Context

The image starts one slot. Changing the bootstrap script replaces the rental.

## Decisions

Apply concurrency after bootstrap through Ansible. Multiply the requested
per-slot context by the slot count for the server context argument. Check
the active slot count through the server properties and the context exposed
to Codex through the model API.

## Risks and rollback

A larger cache can exceed GPU memory. Preserve the previous launcher line
and use the existing recovery block if startup or validation fails.
