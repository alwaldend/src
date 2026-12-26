## Decisions

Share the existing work list for discovery and task counts. Resolve a named change among direct active directories before loading it. Use the pinned CLI's artifact graph and apply guidance in the same process, so custom schemas and skipped outputs follow the existing workflow.

## Trade-offs

Summaries omit templates and full project constraints. They point callers to the owning instructions before acting. A checked task list still requires acceptance review.

## Verification

The launcher fixture checks planning, skipped artifacts, apply states, active directory selection and the unchanged upstream list. During implementation this change's JSON summary was 1,455 bytes against 5,920 bytes for full status and apply instructions together. This observation covers the discovery output on this checkout. Complete instructions remain necessary before acting.
