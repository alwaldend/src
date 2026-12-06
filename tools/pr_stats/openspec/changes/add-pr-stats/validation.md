## Command verification

A local HTTP fixture exercised the Forgejo and GitHub API paths and pagination,
including a short first page, an inactive week, UTC boundaries, an older PR
merging during the window, median merge time, and an HTTP failure on a later
page. Both reports matched the expected table, and the failed request produced
no HTML. A separate public GitHub run against alwaldend/src also rendered
a report.

The live alwaldend/src report was generated on 6 December 2026. A second
read through the Forgejo API, with a different page size and order, checked
all 12 report rows against 213 pull requests. The last completed week began
23 November and had 73 opens, 70 merges, and 7 unmerged closures.

The full shared Bazel cache blocked the first build. A task-local Bazel output
base with the shared disk cache disabled completed the tool build without
changing host configuration.

## Current-week verification

The Forgejo and GitHub fixtures excluded events at the cutoff and compared
the partial week with the same elapsed period of the previous week. An event
later in the previous week changed its full total while leaving the comparison
unchanged.

An independent read of 214 Forgejo PRs confirmed all 13 src report rows
and the current-week comparison at the 6 December 2026 report cutoff.

## Theme verification

A browser check opened the report with a light system preference, verified
the dark default, and exercised the switch in both directions. The computed
page background changed with the selected palette. The independent Forgejo
comparison still matched all 13 rows of the regenerated report.
