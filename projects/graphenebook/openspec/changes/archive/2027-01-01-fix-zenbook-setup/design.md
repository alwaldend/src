## Context

The desktop runs Setup Wizard for user 10 while user 0 runs in the
background. It advertises a secure lock screen and no face or fingerprint
sensor. The biometric activity exits immediately and cancels Security.

## Goals / Non-Goals

Allow setup to advance, including Back and an explicit choice to skip.
Keep credential enrollment available. Do not pre-provision the desktop,
set a default credential or change platform protections.

## Decisions

Use the existing lock-screen setup action on the sensorless desktop.
Report an explicit skip from Settings after confirmation. Let the
interactive administrator set device provisioning when finishing setup
in headless system user mode. Exercise real setup windows on the USB guest.

## Risks / Trade-offs

The Settings patch depends on the pinned setup result codes. The emulator
cannot attribute a separate physical reset to a particular laptop driver.

After the wizard set both completion flags, the launcher took focus
and SystemUI crashed while drawing the unlock ripple. A software canvas
cannot draw the runtime shader. Keep the underlying content and animation
callbacks and restrict the overlay to hardware canvases.
