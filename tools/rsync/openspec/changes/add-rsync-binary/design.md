## Decisions

Pass the host executable name and fixed arguments to `al_binary_run`.
Use `tools/rsync` as the owner of the macro, default target, and documentation.

## Risks / Trade-offs

The invoking host must supply `rsync` on PATH.
