## 1. Corrections and measurement

- [x] 1.1 Test and implement deduplicated local request accounting, including compactions and an explicit legacy fallback. Compare both saved runs.
- [x] 1.2 Preserve first and latest approval times and test reopening, revisions and late correction delivery.
- [x] 1.3 Test and implement resumable blind sampling for current approvals, including changed pairs and bounded waiting.

## 2. Procedure and verification

- [x] 2.1 Update the guide, skill and evaluation cases for fresh batch contexts, rolling samples and CLI waits through final checks. Run offline skill validation.
- [x] 2.2 Replay the saved batch in isolation, verify the exported measurements, and run book tests, specification checks and lint.

## Verification

- Reproduced missing request accounting, lost first-approval time, missing blind excerpts, shortened legacy notes and missing preview context in focused tests. Regressions cover duplicate and foreign records, interrupted waiting, missing historical evidence, manual revisions, repairs, a queued late correction, stale sample tokens and damaged packets.
- Replayed two saved batches with local request records and independently checked every role. The four dedicated workers accounted for 557 requests including eight compactions in the earlier run and 594 including seven in the later run. Final review waits were 1m30s and 7m13s. The latter ended on an earlier entry. Historical first approvals remain unavailable.
- The isolated command replay returned all 22 entries as their approval files became available and showed 134 aligned paragraphs, including both complete notes. The context preview did not start a drafting timer. This tests delivery and matching, without a new editorial judgement or measured speedup.
- All 14 book, skill discovery and Buildifier tests passed. Semantic lint completed. The rendered actor diagram, offline evaluation configuration and skill package were checked. Offline validation does not grade model responses.
