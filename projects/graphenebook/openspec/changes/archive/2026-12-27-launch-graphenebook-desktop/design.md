## Context

Guest SwiftShader crashes in generated code. Host Lavapipe works with
Skia OpenGL. The interactive desktop administrator is a separate Android
user. The wizard expects biometric enrollment and only provisions the
whole device for the system user.

## Goals / Non-Goals

Provide a local development desktop. Installation media, host networking,
persistent data and a production setup wizard are outside this change.

## Decisions

Stage the pinned tools and writable image copies in a temporary directory.
Keep Cuttlefish and ADB on private loopback. Use host rendering and set both
setup flags over ADB for the new guest before entering the session.
Keep the browser and command interface in the same private network.

## Risks / Trade-offs

The software renderer trades speed for compatibility. Cuttlefish sandbox
mode depends on the pinned client's directory layout. Test a real boot
when updating the client or guest. A development session skips enrollment
and must not hold personal data.
