## 1. Verify originals

- [x] 1.1 Test and preserve attribution through paired revisions.
- [x] 1.2 Test structural comparison and contextual spelling warnings.

## 2. Improve handoffs

- [x] 2.1 Test retrieval of earlier terminology and bundled searches.
- [x] 2.2 Verify distinct edit counts and approval and delivery timing.
- [x] 2.3 Update the skill, evaluation cases and command documentation.
- [x] 2.4 Run affected tests and verify representative outputs.

## Verification

Reproduced missing translation credits, stale glossary review, lost or
moved separators, misleading correction counts and missed historical
names in focused tests. The translation suite passes. A replay of 29
handoffs recovered the missing names within two examples per range.
This measures retrieval coverage, not future translation speed.

The comparison command checked 55 original snapshots and all 89 recorded
separator decisions. Replacing either text or its alignment invalidates
the decisions. A fresh entry measured zero requests and a repeated edit
measured two requests at one position. Older histories remain unmeasured.
The skill keeps pin changes and repository formatting outside active
reading so they cannot interrupt a waiting reader.
