## Context

The existing workflow binds a sample to each current approval. Repeated
samples can show only unchanged passages. The glossary parser loses aliases
on mismatched rows. Repair and retry paths also obscure the amount of rework.

## Goals / Non-Goals

Preserve the sequential translator, independent reviewer and reproducible
benchmark. Keep unpublished advice local. Exclude prior findings from blind
review. Keep all existing publication checks.

## Decisions

Check changed passages separately from the deterministic benchmark count.
Stage provisional terms as advisory context. Validate paired glossary rows
before they silently miss translations. Preserve the history of the original
source and measure edits against the proper revision. Show rate changes by
interval, including elapsed time spent in compaction when available.

## Risks / Trade-offs

Legacy samples and histories can lack enough evidence. Fall back to an
explicit check or report missing coverage. Distinguish aliases from a
single translated title that contains commas. Rates alone cannot establish
a change in quality.
