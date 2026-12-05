## Why

Reviewing X follows against local interaction reports required account-specific browser automation. A reusable browser tool can perform the same review with user-selected criteria and preserve mutual follows.

## What Changes

- Add a userscript that reads a local interaction report and matches the signed-in account's Following rows by X account ID.
- Provide a manual review mode and an explicitly started, paced unfollow run.
- Verify browser confirmations, preserve mutual follows, and pause for rate limits or an unverified result.

## Capabilities

### New Capabilities

- `x-following-review`: Review and unfollow report-matched accounts in the X Following list.

### Modified Capabilities

None.

## Impact

Adds an internal developer tool under `tools/x_unfollow`. The user supplies the report and signed-in X session.
