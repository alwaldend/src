## Why

The Minisign follow-up delivery paid two discovery costs in the delivery
verification surface. The delivery package test log carried no per-test
results, so confirming that a specific test ran required a filtered run of
the test binary. Forgejo publication inspection reported
`inspect_pull_request` when the only pull request matching the head branch
was closed or merged, although the report already identified the pull
request's state and head; a branch reused after a merge therefore required
resolving the closed pull request before creating the follow-up pull
request.

## What Changes

- Pass `-test.v` to the delivery package test binary so the test log
  reports every test name and result.
- Treat a closed or merged pull request as history in Forgejo publication
  inspection: the candidate's next action derives from the branch shape, and
  only ambiguous open matches, more than one open pull request for the exact
  head, require inspection before proceeding.
- Update the Forgejo inspection reference so the documented
  `create_pull_request` meaning matches the classification.

## Capabilities

No software requirement changes beyond the inspection classification;
`skip_specs: true`.

## Impact

`projects/al/internal/delivery` (test target arguments, publication
inspection classification, and its tests) and the al-delivery skill's
Forgejo inspection reference with its refreshed discovery projection. The
aggregate delivery commit for this task also documents the generated skills
check target in the `rules_skills` README with its own change record.
