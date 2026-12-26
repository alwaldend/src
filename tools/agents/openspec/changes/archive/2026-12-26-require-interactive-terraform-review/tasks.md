## 1. Agent workflow

- [x] 1.1 Update root policy and canonical Terraform guidance; inspect the diff
      for text-mode review, interactive approval, retained scope, and incompatible
      target handling.
- [x] 1.2 Update evaluation cases before implementation; validate their pinned
      Promptfoo configuration and document the limits of offline evidence.

## 2. Artifact audit and delivery

- [x] 2.1 Inspect existing workspaces and temporary directories for leftover
      plans; record metadata, scope, and inaccessible paths without exposing values.
- [x] 2.2 Validate the OpenSpec change, skill packaging, repository quality, and
      affected semantic lint; record the results and complete local review.

## Archive review

Root policy and Terraform instructions require reviewing the actual
interactive apply plan and reject workflows relying solely on saved plans.
