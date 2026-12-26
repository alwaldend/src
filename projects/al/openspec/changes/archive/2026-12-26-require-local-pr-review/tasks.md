## 1. Delivery review procedure

- [x] 1.1 Add evaluation scenarios for local review and remote feedback cycles;
      verify the offline Promptfoo configuration target passes.
- [x] 1.2 Require local review before PR creation and updates, including changed
      rebased candidates; inspect the full procedure and generated discovery copy.
- [x] 1.3 Preserve guarded remote feedback handling after every publication;
      inspect the reference workflow against the specification scenarios.

## 2. Validation and delivery

- [x] 2.1 Regenerate skill discovery, verify generator stability, and pass skill,
      discovery, OpenSpec, repository quality, and affected semantic lint checks.
- [x] 2.2 Locally review the complete working-tree diff with `review-agent` and
      fix any actionable findings before publication; retain a bounded result.
- [x] 2.3 Review PR-local legacy and retain compatibility with verified existing dependencies.

## Current behavior at archive

Delivery instructions require local and simplification review plus
post-publication feedback checks. Guarded review replies now use the
preparation receipt.
