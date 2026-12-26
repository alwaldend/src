## Context

The book workspace already holds per-entry frozen sources, submitted translations, approvals and corrections. Batch validation and publication remain with the coordinator.

## Goals / Non-Goals

Preserve sequential writing, concurrent reading and independent decisions. Keep benchmark sampling optional and local. Do not change global agent settings, the S3 layout or previously approved text.

## Decisions

- Begin each batch in fresh contexts with a compact glossary and story handoff. Reuse those readers across every chapter in the batch to retain continuity. Use the existing blocking CLI for final feedback to avoid a separate message queue.
- Use one resumable sample command over the requested range. Bind each check to a currently approved revision and retain the displayed sample for audit. Select paragraphs from stable source identity, independently of draft wording. Waiting until the entire batch is ready delayed actionable findings.
- Track first approval separately from the mutable authorization. Prefer local response IDs over cumulative counter differences because the latter can miss compaction. Keep a labelled fallback for older logs.

## Risks / Trade-offs

- Fresh contexts may lose narrative detail. Limit the handoff to confirmed recent events, glossary matches, unresolved questions and recent endings. Check uncertain references in the original.
- Additional blind checks cost time. Run them concurrently and verify every changed pair before benchmark delivery. Preserve the existing full bilingual review.
- Scratch files can be absent or stale. Require current pair evidence for checks, and leave historical measurements unavailable where they cannot be recovered.
