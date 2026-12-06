---
title: Pull request statistics
description: Weekly pull request reports for Forgejo and GitHub
---

Run this command to generate a standalone HTML report for the src repository.

```sh
mkdir -p out/pr-stats
bazel run //tools/pr_stats -- \
  --repo https://forgejo.alwaldend.com/alwaldend/src \
  > out/pr-stats/src-weekly-prs.html
```

Open the file in a browser. The report uses the site's shared dark palette
by default and works offline. Use the Dark mode switch to choose the light
palette.

Forgejo is the default forge. Use `--forge github --repo https://github.com/OWNER/REPO`
for GitHub. Both public APIs support anonymous requests. For authenticated
reads, inject a token scoped to the selected HTTPS forge and pass its variable
name with `--token-env`. The client reads all pages and does not follow redirects.

The report covers the current UTC week through the time of generation and
the 12 completed Monday-to-Sunday weeks before it. Use `--weeks` to change
the number of preceding weeks or `--as-of YYYY-MM-DD` to report through
the end of an earlier UTC date.

Opened, merged, and closed-without-merge counts use each event's date.
Unmerged closure counts reflect currently closed PRs and their latest
closure timestamps. The APIs do not expose prior closure events in the PR
list. Median time to merge uses the elapsed times of PRs merged that week.
For a partial week, the top summary compares the same elapsed time in the
previous week. The weekly totals table shows full totals for completed weeks.
