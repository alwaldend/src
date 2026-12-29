## Context

The shared configuration includes four more standalone plugins than certificate login.

## Decisions

Refresh all registered helpers together and let shared AL command wrappers use cached plugins. Preserve typed source targets, CLI arguments and offline validation.

## Risks / Trade-offs

Verify generated dependencies and offline outputs. No authentication or deployment.

## Verification

An isolated refresh populated seven files, repaired deliberately stale copies and respected an explicit destination. Vault and Forgejo built with repository downloads disabled. The generated AL configuration matched the source configuration after accounting for the five executable paths. CI, release and ARM used source. The separate Terraform command runner still builds from source.
