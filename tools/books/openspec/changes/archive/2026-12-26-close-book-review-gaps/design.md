## Context

The readers already share local CLI queues, approval fingerprints and an exclusive publication lock.

## Goals / Non-Goals

Keep one sequential translator and an independent reviewer. Preserve human decisions, ongoing validation and interrupted uploads. Keep diagnostics local. No live publication or changes to chapter size are needed.

## Decisions

- Save numbered objections against the exact displayed sample. Skip that revision while pending, wake the reviewer and let the reviewer explicitly reopen or dismiss. Serialize decisions with publication. Never treat a finding as an approval.
- Name the first ID and count for release. Preflight the full ordered group before using the writer, including pending objections and required benchmark checks. Reuse matching pins on retry. Intermediate validation may still inspect a shorter prefix.
- Use matching local CLI receipts and recorded session events for timings. Distinguish missing data from zero. Keep existing bounded continuity and avoid repeated context after compaction.

## Risks / Trade-offs

The caller must preserve the initial bounds when resuming publication. Revisions must invalidate stale objections and sample receipts. Measurements can overlap and do not establish worker utilization.
