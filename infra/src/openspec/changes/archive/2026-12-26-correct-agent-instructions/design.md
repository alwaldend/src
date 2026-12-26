## Context

The pinned review skill assumes the checkout represents the candidate.
Local changes can also affect evidence collected after the diff.

## Decisions

Keep the override in the repository policy. Apply authority by request and
order new regression coverage relative to each fix. Verify review commands
with a divergent checkout, staged work and an unstaged correction.

## Recovery

Git identifies the candidate. Recheck mutable inputs before resuming and
record incomplete validation separately from completed work.
