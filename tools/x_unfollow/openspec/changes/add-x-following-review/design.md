## Context

The report includes string account IDs and nonnegative integer interaction totals. X keeps Follow controls in virtualized rows and exposes an account ID, current handle, and follow-back indicator in the browser.

## Goals / Non-Goals

- Keep reports local and match on account IDs.
- Support dry review and explicitly requested sequential unfollows within the signed-in account's own Following list.
- Retain the native confirmation dialog and observe the UI and response before advancing.

## Decisions

Use a dependency-free browser userscript with a file picker, maximum interaction count, review controls, and a stoppable run. Coordinate automatic runs with Web Locks and retain the cooldown deadline in local storage. Pause for at least one minute on HTTP 429 before retrying a verified row. Traverse rendered viewports and report a stalled list as an interruption.

## Risks / Trade-offs

X can change its controls, dialog, or response. An unverified response stops the run and leaves the native UI available for inspection.
