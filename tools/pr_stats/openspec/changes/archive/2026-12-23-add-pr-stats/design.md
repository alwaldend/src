## Decisions

- Normalize the pull request list APIs to creation, merge, and closure dates.
  Read all pages because an older PR can merge during the reporting period.
- Use Monday-to-Monday UTC weeks with a selectable cutoff and window. Append
  the reference week to the completed weeks and label it when partial. Compare
  its totals with the same elapsed period of the previous week. For each
  week, calculate median elapsed time to merge for PRs merged in that week.
- Use the existing application stylesheet compiler and embed the result in
  the HTML. Render the chart and its numeric table from the same aggregation.

## Verification

Exercise pagination, week boundaries, older PRs merged during the window,
empty weeks, a midweek cutoff, and HTTP failure behavior with a local fixture.
Generate the src report from the public Forgejo API and compare the weekly
totals and elapsed-period comparison independently.
