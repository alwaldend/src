---
name: spellcheck-and-review
description: >-
  Proofread user-supplied prose and review its substance, including factual
  accuracy, reasoning, and missing context. Use when the user requests both
  editing and a content review or fact-check.
---

# Spellcheck and review text

1. Read and apply [spellcheck](../spellcheck/SKILL.md) to the editable text.
   Keep supplied sources and evidence outside the editing payload. Preserve
   the author's factual claims in the proofread and readability revisions.
2. Read and apply [quality-assessment](../quality-assessment/SKILL.md) to the
   substance. Assess whether the evidence supports the material claims and
   whether the conclusions follow. Flag missing context when it would change
   what the intended audience takes away. Treat opinions and predictions as
   judgments and assess their supporting reasons separately.
3. Check material factual claims against supplied evidence and use available
   research tools to consult relevant primary sources when needed. Respect
   the user's source limits. Check dates, versions, and scope before drawing
   a conclusion. Cite each source beside the finding it supports. If a claim
   remains unverified, state what evidence would resolve it.

By default, return the spellcheck result first, including its readability
review and any readability revision. Then add `## Content review` with a
concise assessment and the material findings. Explain confirmed errors with
supported corrections. Call out unsupported claims and meaningful gaps.
When there are no checkable factual claims, say so and assess the reasoning
or context where relevant. Apply substantive corrections to the text only
when the user requests them. Follow any explicit output instructions.
