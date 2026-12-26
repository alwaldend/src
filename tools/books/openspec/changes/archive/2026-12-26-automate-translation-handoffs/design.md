## Context

The readers already share a pinned workspace. Repeated manual invocations spend context on routine validation, metadata lookups and receipt checks.

## Goals / Non-Goals

Keep ordered independent approval, sequential translation, recovery and writer isolation. Keep local commands useful for manual recovery and published revisions.

## Decisions

Coordinate validation and explicit decisions through the review command. Use the existing handoff records for both readers. Stage bounded groups of inspected source previews. Expose concise book, arc and entry context, including terms resolved ahead of drafting. Verify local approvals against managed readback. Reserve the source editor for actual source and terminology work.

## Risks / Trade-offs

A concurrent edit or changed glossary can invalidate a review. Recheck exact inputs and report stale decisions. Keep automated operations local until explicit publication. Check quality through independent blind sampling and measure costs including source preparation.
