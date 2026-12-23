## Context

The trailing icon slot reduces the width of every line.

## Goals / Non-Goals

Restore normal horizontal padding without changing clipboard behavior.

## Decisions

Keep Clear beside Input. Align the clipboard actions at the opposite end
of each title row. Reserve the same row height when the result is empty.

## Risks / Trade-offs

Check that title actions remain separate and the boxes retain equal height.
