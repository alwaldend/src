## Review scenarios

The previous guidance asked for simplification but left hardcoding implicit.
A review could collapse the two branches to a single call with 2 CPUs and still
miss the broken 4-CPU profile.

The shared review step now asks both the caller and any independent reviewer
to trace the configured count and check for redundant branches. One call with
the selected count preserves both profiles. The required `CIDATA` label stays
fixed. The existing simplification case also checks compatibility with a
supported caller.

## Verification

The skill built successfully. Regenerating discovery produced a byte-for-byte
match with the canonical instructions. The offline Promptfoo configuration,
discovery, routing and Buildifier tests all passed. Offline validation checks
that the case loads. It does not evaluate a live model's response.
