# Verification

The report's synthetic test covers local and inherited request IDs, duplicated
input files, unmetered threads, cached input, contradictory usage records,
malformed data and approval repetition with differing verdicts. The launcher
processed 626 completed or unchanged rollouts selected from the audit window.
Four changing rollouts were excluded. It observed 38,091 distinct responses,
including 8,137 recognizable approval requests and 70 rapid context repeats.
These counts establish coverage of the available records only.

The approval and delivery cases passed answer and file comparisons with both
instruction bundles. Observed reads selected the relevant skill in each run.
The delivery case also read the Forgejo reference. Both subjects stayed within
the fixture. A line search for delivery originally returned the entire
18,897-byte candidate catalog. It now returns the 230-byte entry. Parsed
records were identical before and after the formatting change. A second pair
of delivery runs with the updated coordinator passed. These exploratory runs
cannot establish a general token reduction.

## Follow-up for the Codex review runtime

Rapid repeats across review contexts can represent distinct decisions. The
upstream runtime owner can correlate the originating action and retry identifiers
to distinguish transport retries from new decisions. Measure repeated requests
per completed task alongside review outcomes. Preserve independent policy
evaluation and confirm changed decisions remain possible. No local change to
the runtime, host permissions or approval policy is part of this work.
