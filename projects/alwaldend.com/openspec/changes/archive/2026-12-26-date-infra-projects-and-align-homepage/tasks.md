## 1. Homepage

- [x] 1.1 Record creation dates for top-level Infra projects.
- [x] 1.2 Sort Projects and Infra by date and make the lists responsive.
- [x] 1.3 Verify rendered dates, order, and both viewport layouts.

## Evidence

All 29 Infra links sorted by their recorded dates, newest first. Projects
retained its order. Chromium verified two columns of entries within each
section at 1280px and 1920px and one column at 390px and 768px. Projects
remained above Infra at all four widths, with no horizontal overflow.

## Current behavior at archive

Infra dates remain owned by README front matter. The newer responsive
four-section grid in 9d30a585b replaced the stacked project groups.
