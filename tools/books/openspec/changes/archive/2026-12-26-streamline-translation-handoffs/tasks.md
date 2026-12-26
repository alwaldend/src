## 1. Local handoffs

- [x] 1.1 Test and implement sequential range updates, explicit edits and automatic submission.
- [x] 1.2 Test and implement bounded context and correction pickup.
- [x] 1.3 Reproduce a concurrent checkpoint mismatch and support safe reconciliation.

## 2. Verify and document

- [x] 2.1 Update command examples and the book skill.
- [x] 2.2 Verify a complete offline handoff, revalidation, approval and retry safety.

## Acceptance

The regression tests first reproduced unbounded chapter context, a missing
resume position when corrections were open, repeated history and a rejected
checkpoint after a concurrent edit. The translation suite now checks those
cases, replayed appends, changed sources, explicit fixes and fresh approval.

An isolated CLI replay used the previous batch's 63 ranges and 7,548 blocks
across 22 entries. One initial lookup and 63 advances reproduced the exact
draft and validated bytes, with one synthetic correction in each of the 20
numbered chapters. It neither approved nor published the replay. This checks
the command count for that fixture. Live generation speed and token savings
remain unmeasured.
