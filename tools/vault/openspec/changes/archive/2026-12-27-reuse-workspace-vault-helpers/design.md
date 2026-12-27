## Context

The shared configuration includes four more standalone plugins than certificate login.

## Decisions

Use the shared command configuration and AL executable in the workspace Vault command map. Keep certificate login scoped to its smaller configuration.

## Risks / Trade-offs

Verify generated dependencies and offline outputs. No authentication or deployment.

## Verification

The workspace analysis test checks the launcher, five plugins and checkout CA. A fresh Bazel output directory with repository downloads disabled built the workspace commands and ran certificate login help. Removing one plugin selected only its source fallback. No live authentication was attempted.
