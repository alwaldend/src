## Context

The standalone editor currently has a single editable field.

## Goals / Non-Goals

Exercise both selection workflows before integrating inference.

## Decisions

Use Android PROCESS_TEXT with separate labels. The quick action immediately
returns the selection to its caller. The open action launches the existing
editor with a draft. Derive the result from the draft with the same identity
operation used for quick checks. Only explicit copy buttons write the clipboard.

## Risks / Trade-offs

Check real caller results, read-only selections, repeated edits, clipboard contents,
and small windows with the keyboard open. Keep both cards reachable by scrolling.
