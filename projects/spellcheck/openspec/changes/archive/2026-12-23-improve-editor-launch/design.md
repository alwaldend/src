## Context

The title already has the app bar's standard inset. The text field adds
a second inset to its contents.

## Goals / Non-Goals

Align the title, word count and draft. Keep branding out of the header.

## Decisions

Use Android adaptive icon resources and a shared text inset. Request
the keyboard on the first focused window and respect later dismissal.

## Risks / Trade-offs

The system controls software keyboard availability. Check both cold and
warm launches as well as manual dismissal on a software-keyboard emulator.
