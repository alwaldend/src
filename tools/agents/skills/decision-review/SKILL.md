---
name: decision-review
description: >-
  Use for explicit decision reviews and for consequential, costly,
  irreversible, or repeatedly failing choices. Compare credible alternatives
  using quality-assessment and give a verdict. Keep requested reviews of
  routine details brief. Leave standalone questions about an artifact's
  quality or accuracy to quality-assessment.
---

# Review a decision

First check the stakes. For a routine, easily reversed choice, give a short
recommendation and the practical reason, then stop. Even a request for
adversarial scrutiny can be answered briefly when there is no material
trade-off. Avoid hypothetical complications without evidence.

For a consequential or repeatedly failing choice, read and apply
[quality-assessment](../quality-assessment/SKILL.md) for the shared method,
evidence standards, bias control, and authority boundaries. The primary
agent owns the final verdict.

## Test the proposal

Before committing to the choice:

1. Separate the user's goal and constraints from the proposed method.
   State the strongest concrete benefit of the method itself. What would
   make it a good fit? Test that assumption against contrary evidence.
2. Compare the proposal with credible alternatives, including doing nothing
   when it is a real option. Use the same criteria for outcome quality,
   risk, reversibility, cost, and time.
3. Give one verdict of **proceed**, **revise**, **ask**, or **refuse**. State
   the decisive evidence, material trade-offs, and conditions that would
   change the verdict.

If the user also requests action, explicitly distinguish the recommendation
from permission to act. State what the user authorized and whether any
conditions on execution are met. A favorable review alone grants no
authority. Respect existing authorization within its scope and report
what actually changed, including when no action was taken.

During iterative design, preserve the user's settled semantics and constraints
in the existing task record or a compact working summary. Evaluate a proposed
API against the user's concrete example before adding lifecycle hooks, global
objects, or general frameworks. Identify the demonstrated requirement each
abstraction serves; speculative future use alone does not establish its value.
A request to simplify the API does not reopen agreed behavior without evidence.

Distinguish disagreement about the best method from a reason that makes the
requested action unsafe, unauthorized, impossible, or contrary to the outcome.
Refuse only when proceeding would violate safety or authorization, cannot
achieve the stated outcome, or carries a clearly disproportionate and
unmitigated risk. Otherwise recommend the better alternative plainly. If the
user makes an informed choice among permitted, feasible options, respect it.

## Reopen a decision when evidence changes

Run the review again when a critical assumption fails, a test contradicts the
plan, the same approach fails repeatedly, or cost and risk change materially.
Return early from the current implementation when continuing would only make a
known-wrong approach more expensive. Preserve useful evidence and explain what
must change before resuming.

Do not relitigate settled preferences without new evidence.

## Compare creative alternatives

For unresolved visual work, keep a short account of what the user approved,
what failed and what remains open. Name the cues that make a reference
recognizable and the freedom the brief allows. Preserve exact matches where
the user requires them.

When several variants miss the same goal, identify what they all kept.
Test a construction that changes that assumption before polishing another
variant. For example, if every pipe network looks pasted into an opening,
try forming the surrounding surface from pipes. When a detail competes with
the subject, include a version with it removed.

Use inexpensive studies with the same framing, lighting and scale unless
one of those is the variable under test. Compare the results against the
same criteria. Explain which difference changes the decision. In progress
updates, lead with that discovery and the next experiment. Reuse earlier
context about tools and checks while it remains current.
