## 1. Local workflow

- [x] 1.1 Test and implement coordinated independent review with validation and metadata.
- [x] 1.2 Test and implement grouped preparation, bounded continuity, advance terminology and correction-only handoffs.
- [x] 1.3 Automate publication verification and update the CLI documentation, skill, diagram and evaluations.
- [x] 1.4 Exercise the integrated workflow on the next batch and assess performance and quality.
- [x] 1.5 Verify that follow-up repairs compare the previous workspace to the current source pin. Align the evaluation name with the two-reader workflow.

## Verification

- Focused negative tests reproduced missing handoffs, repeated correction output, stale checkpoints, source changes and missing receipts. Coordinated review, timing, preparation, preview and readback tests passed after implementation.
- Independent inspection found two additional failures. Single-entry preparation changed the formatting of unchanged pinned originals and a blocked normalization could prevent an explicit correction. Reproduced both, fixed the shared workflow and covered single-to-group retries, unquoted YAML, heading-only Markdown and ambiguous ads.
- The book suite, skill configuration, generated skill checks and Buildifier passed together. Built the CLI and skill, linted the book targets, and inspected the rendered actor diagram.
- The live exercise covered 23 consecutive entries and 57 drafting ranges with one translator and one independent reviewer. A separate reader checked 130 selected paragraphs and verified the one correction. All 46 materialized files matched their approved pairs.
- The reviewer received work ahead of the previous entry’s final approval at 21 of 22 transitions. Execution calls by the translator fell from 8.86 to 7.62 per 10,000 words relative to the previous twenty-chapter batch. Throughput fell from 1,709 to 1,473 words per minute. Effective long-write speed fell from 42.3 to 36.5 output tokens per second. The observations do not isolate the effect of the command changes.
- Fifteen originals needed another pass after submission. Preserve the initial drafting record for benchmarks before replacing a reference and check heavily damaged sources against a second edition earlier. The skill and README now cover these cases. Keep full independent review on repaired pairs.
- Final review found an incorrect comparison between the previous workspace and a proposed repair. Regression tests reproduced both accepting an unrelated upstream change and rejecting a valid follow-up. Both passed after keeping the pinned original separate from the proposed correction.
