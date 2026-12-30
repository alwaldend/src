## 1. Check terminal visibility

- [x] 1.1 Reproduce the false pass on white terminal windows.
- [x] 1.2 Reject obscured text and confirm the original video still passes.

## Evidence

The original test accepted a copy with both terminals painted white.
The updated test rejected it at 1 second and caught a separate 80%
white overlay on the cluster terminal at 17 seconds. The original
recording passed with 85–87% of the source text contrast.
