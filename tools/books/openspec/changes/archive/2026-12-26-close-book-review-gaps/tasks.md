## 1. Workflow

- [x] 1.1 Test and implement revision-bound blind objections, independent decisions and wait wakeup.
- [x] 1.2 Test and enforce exact publication bounds, readiness and retries.
- [x] 1.3 Measure compaction time and blind handoff latency with regression coverage.

## 2. Delivery

- [x] 2.1 Update reader instructions, skill evaluations and CLI examples.
- [x] 2.2 Verify the workflow on isolated inputs, run repository checks and review the candidate.

## Verification

- Focused tests reproduced a waiting reviewer missing a report, invalid and stale decisions, an incomplete release reaching a writer and a retry losing confirmed sample coverage. The corrected cases passed. Review also covered pinned revisions and findings outside displayed excerpts.
- An isolated replay checked 134 aligned paragraphs in 22 entries. A blocking reviewer received the synthetic finding within one polling interval. The local writer saw no calls for a missing middle validation or stale final sample. After interruption at four entries the original range resumed with 18, matching every pin with no duplicate calls.
- Independent sums for two saved runs matched the recorded local compaction durations for the translator and reviewer. Token totals for all five roles were unchanged. Timings can overlap. No new model run or live bucket operation was performed.
- The book tests, skill validation, offline evaluation configuration, discovery test and Buildifier checks passed. The actor diagram was inspected. Offline evaluation does not grade responses.
