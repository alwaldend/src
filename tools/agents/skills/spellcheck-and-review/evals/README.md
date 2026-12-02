---
title: Spellcheck and review evaluations
---

# Spellcheck and review evaluations

The case uses a supplied record to exercise a factual contradiction and a
claim that lacks evidence. It checks that proofreading preserves both claims
and that the content review treats each according to the available evidence.

The offline Bazel target validates the configuration and stages the composed
skill and its two prerequisites. The shared Codex eval harness does not stage
a web research tool or control external sources, so there is no live test for
source discovery or verification. Offline validation makes no model calls.
