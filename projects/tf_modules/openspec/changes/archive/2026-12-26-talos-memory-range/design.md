## Decision

Keep `memory_gib` as the upper bound. Convert both bounds to MiB for
the existing seeded VM module, explicitly passing the maximum as the
minimum by default because the seeded module otherwise halves it.

## Risks

XCP-ng can reclaim memory down to the requested minimum. The workload
and control plane must fit at that limit to remain available.
