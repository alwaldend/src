## Context

The pinned GrapheneOS m command delegates to soong_ui.bash. Interactive setup also reads the clock and prior outputs.

## Goals / Non-Goals

Provide a sandboxed invocation with explicit build inputs. Device porting and full platform validation are separate work.

## Decisions

Execute the checkout's entry point directly. Pass product and build identity explicitly, isolate the output and home directories and limit PATH to declared tools. Export only requested files.

## Risks / Trade-offs

The upstream script still uses the execution platform's Bash and probes the host. A fixture verifies the invocation contract without claiming full reproducibility.

## Incremental development

By default, use a serial Bazel worker to keep a single private OUT_DIR for the active
configuration. Bazel owns worker lifetime and restarts workers on tool
changes. Preserve intermediate files between compatible requests while
refreshing HOME, PATH and TMPDIR. Keep a one-shot override for clean verification and production builds.

## Host command bootstrap

Reuse output collection and worker state for Microfactory commands.
A separate entry point sources the checkout's library directly, so the
caller can build selected tools without a lunch product or a platform build.
