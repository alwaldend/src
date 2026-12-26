## Context

The exact discovery check verifies installed files. A discovered skill can
still lack a routing instruction.

## Decisions

Use the public `SkillsWriteInfo` names from `//.agents:write_skills` as the
expected set. Compare them with the skill columns in the root and delegated
OpenSpec tables. This keeps the test independent of the checkout layout
and avoids maintaining another catalog.

## Limits

The test checks coverage and obsolete names. The review evaluation describes
behavior that requires a real Git history to verify.
