## 1. Translation workflow

- [x] 1.1 Cover read-ahead, context, timing and acceptance with behavioral tests.
- [x] 1.2 Implement handoffs, statistics and concise validation output.
- [x] 1.3 Document bounded waits and verify the workflow with the CLI and live run.

## Verification

- Focused tests reproduced missed usage aliases, read-ahead stalls, repeated
  diagnostics and missing range timings. The translation suite passed
  after the fixes, including stale data and published revisions.
- In the five-chapter run the reviewer read ahead at all four transitions
  with no separate tool waits or checkpoint mismatches. Revalidation
  summarized 28 unchanged findings in the five final reports.
- The CLI recorded 16 ranges. The translator received matching usage
  aliases and issued four searches. From translator start to final approval,
  throughput was 1,513 English words per minute over 22 minutes 2 seconds.
- Compared with the preceding 20 chapters, reviewer calls per 10,000
  approved words fell from 28.7 to 20.4. Uploader calls increased from
  14.8 to 23.1. The short run included two heavily damaged originals.
  Translation throughput fell 11.5% and uncached input per word rose 19%.
  The new handoffs reduced polling. The run did not demonstrate a speedup.
