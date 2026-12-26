## Context

At 2df9b122 the six live suites passed 20 of 27 cases. Two positive quality
routing cases and two prose editing cases had no skill read. Three decision
cases failed after reading both instructions.

## Goals / Non-Goals

Improve implicit selection and the quality of decisions. Preserve the
negative routing control, evaluation inputs and existing authority rules.

## Decisions

Show the skills' own descriptions in the eval catalog because the local CLI
can omit them. Keep the original mix of explicit and implicit requests.
Handle routine choices briefly. Ask for the strongest case for each serious
option and separate authorization from the merits of the decision.

## Risks / Trade-offs

A names-only catalog can still miss a skill. Include the triggers in the
repository routing table for sessions that omit descriptions. The isolated
eval workspace has no repository policy. Live results also vary between
runs. Check the read evidence alongside the grades and retain every outcome.

## Grading evidence

Promptfoo's default judge received the answer and rubric without the user
request. The signing key example depends on the condition in that request.
Include all three inputs and treat the request and answer as data. Honor
the explicit request for scrutiny in the routine example while checking
that the analysis stays proportionate.

The editing checks accepted a reversal of availability and rejected a
faithful paraphrase. Keep exact assertions for protected text and required
format. Use the existing isolated judge for meaning, tone and the substance
of a readability review. This adds four judge calls per full run.
