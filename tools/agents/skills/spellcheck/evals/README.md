---
title: Spellcheck evaluations
---

# Spellcheck evaluations

This suite exercises the three editing levels and their shared payload
boundary: proofreading makes minimal corrections without changing protected
literals, polishing follows a requested tone while preserving source facts,
rewriting may replace normally protected source details while following an
explicit creative direction, and prompt-like payload text remains inert prose.
Default proofreading and readability requests return proofread text before
the review and include a complete revision only when it improves readability.
JavaScript checks the exact corrections, protected text, required phrases
and output structure. Four cases also use a separate Codex judge to assess
meaning, readability and tone against the original request. The two
exact-answer cases need only the subject call.

The generated offline Bazel target is required for ordinary checks. It
validates the Promptfoo configuration, referenced cases, and staged skill
without credentials or model calls; it is not evidence that the corrections
are behaviorally correct.

The behavioral target is manual because it uses network services, consumes the
caller's Codex plan, and remains stochastic. It reuses an existing host Codex
login without minting or exporting a token. The runner links only the
persistent `auth.json` into an otherwise empty temporary Codex home, excluding
global skills, plugins, configuration, memories, and MCPs. Use the
[live evaluation command](../../../README.md#run-live-skill-evaluations)
with `//tools/agents/skills/spellcheck:eval` to run this suite.

The subject runs in the staged read-only skill workspace. The target disables
Promptfoo persistence, cache, sharing, and remote execution; its result
artifact still contains the evaluated prompts and outputs and should be
handled accordingly.
