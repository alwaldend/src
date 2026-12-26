# Cordis usage review

The observed benefit was too narrow to justify starting Cordis by default.
Network probes helped diagnose ingress routing and certificate mismatches.
Repository context lookups returned relevant files and instructions. In a
test of Cordis itself, reusing a digest reduced repeated instruction content
from 18,644 bytes to zero. That test does not establish typical savings.

| Local Codex activity          | Nov 30–Dec 6 | Dec 7–13 to 20:05 |
| ----------------------------- | -----------: | ----------------: |
| Sessions with tool activity   |          230 |                89 |
| Sessions listing Cordis tools |           18 |                15 |
| Sessions invoking a handler   |            6 |                 3 |
| Steps listing Cordis tools    |           18 |                35 |
| Steps invoking handlers       |           16 |                 4 |

In each period, 12 sessions listed tools without invoking a handler. Two of
the six sessions that invoked handlers in the first week investigated Cordis
itself. No observed steps created or promoted runtime packages.

## Method and limits

The review covered local Codex records for this repository in 2026, using
Moscow time. It counted parent and child sessions separately, excluded the
review session and deduplicated replayed tool calls by call ID. Counts refer
to execution steps containing direct Cordis calls. One step can batch several
requests. Tool descriptions and mentions in instructions did not count.

The second period was incomplete. Differences in workload, other clients and
indirect calls limit comparisons. The records show occasional practical use
but do not measure net time or token savings against equivalent shell commands.
