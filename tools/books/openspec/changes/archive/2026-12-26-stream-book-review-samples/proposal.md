## Why

The last translation batch lost time to large inherited contexts, a missed late request and delayed blind feedback. Cumulative session counters omitted seven compaction requests and reapproval overwrote the first approval time.

## What Changes

- Start each batch with one new translator and one new bilingual reviewer carrying only relevant continuity information. Keep each active for the whole batch and wait for corrections through the CLI.
- Offer approved chapters directly to the blind reader, retain the first sample, and recheck changed pairs before finishing the sample.
- Measure first and latest approval separately and count unique local model requests, including compactions, within the chosen time window.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `markdown-books` gains rolling blind checks and accurate batch measurements.

## Impact

The book command, translation scratch receipts, book guide and repository skill change. No new dependencies, storage migration or change to published chapters is required.
