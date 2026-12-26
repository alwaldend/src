## Context

The provider accepts bytes. The existing GiB input can express any whole
MiB count exactly as a ratio with denominator 1024.

## Decisions

Check the converted MiB count before passing the original capacity in bytes.
Reject smaller fractions and nonpositive sizes. This keeps one input for
boot capacity across all lifecycle variants.

## Risks

Rounding could resize a disk. Test the exact byte count and check the
ingress plan for disk changes before applying.
