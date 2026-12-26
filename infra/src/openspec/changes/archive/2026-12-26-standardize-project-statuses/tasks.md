## 1. Review and behavior coverage

- [x] 1.1 Record every project's status disposition and source evidence in review.md.
- [x] 1.2 Extend the inventory E2E fixture before implementation to reject missing,
      multiple, unknown, and malformed statuses and verify deterministic landing
      projections with preserved content and saved artifacts.

## 2. Implement shared lifecycle metadata

- [x] 2.1 Add the shared catalog and README declarations; verify all direct projects
      have one catalog value and retained limitations.
- [x] 2.2 Generate definitions, index statuses, and landing status through inventory
      update; verify E2E checks and identical output on a second run.
- [x] 2.3 Add legacy taxonomy redirects and document ownership; verify representative
      index, landing, documentation, and taxonomy output in the site build.

## 3. Validate and deliver

- [x] 3.1 Validate OpenSpec, repository quality, affected semantic lint, inventory
      E2E, site, and DNS checks on the prepared candidate.
- [x] 3.2 Complete local review and prepare source delivery; record publication and
      remote-feedback outcomes in local delivery receipts for handoff.

## 4. Correct the current development classifications

- [x] 4.1 Apply the user-confirmed active set and revise catalog meanings; regenerate
      the project index and landings and verify the exact declarations.
- [x] 4.2 Validate the revised candidate with repository quality, inventory E2E,
      site, OpenSpec, DNS, semantic lint, and rendered taxonomy membership checks.
- [x] 4.3 Review the complete candidate and prepare source delivery; retain final
      publication and remote-feedback state in local delivery receipts.

## Archive review

projects/statuses.yaml owns the four lifecycle values and the inventory
command derives status fields and rejects drift.
