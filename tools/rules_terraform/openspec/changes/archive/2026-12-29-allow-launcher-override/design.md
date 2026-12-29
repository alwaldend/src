## Context

The private launcher attribute forces consumers to build the bundled Go runner for every invocation.

## Decisions

Keep the target symlink and its generated JSON together. Forward the launcher to the inner invocation so it cannot change the wrapper or CLI selection.

## Risks / Trade-offs

A replacement must understand the checkout's sidecar format. Check the selected executable and its runfiles with a wrapped fixture.

## Verification

The wrapped fixture initially sent the launcher to the outer wrapper and
failed. The command analysis tests now verify the executable and its runfiles
for both explicit and default launchers. The offline version fixture passed.
Two provider-backed targets retained their CLI and both declared provider
archive mappings when built with the cached launcher.
