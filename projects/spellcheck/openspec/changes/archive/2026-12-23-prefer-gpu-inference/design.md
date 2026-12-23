## Context

The pinned LiteRT-LM library has GPU and CPU configurations.

## Goals / Non-Goals

Prefer GPU for both entry points. Keep model selection and overrides intact.

## Decisions

Try GPU after resolving the local file. Retry initialization once with CPU
if GPU initialization fails. Keep the successful backend with the cached
engine and attach it to the completed check, even without token counters.
Do not retry generation or cancelled requests on another backend.

## Risks / Trade-offs

GPU availability depends on the device and model. A failed initialization
adds work on cold loads. Optional native libraries keep CPU-only devices
eligible. A native process crash cannot be caught as a Kotlin exception.
