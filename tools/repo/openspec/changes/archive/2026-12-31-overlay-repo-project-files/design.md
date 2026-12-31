## Context

The Repo extension already verifies a manifest and applies patches.

## Goals / Non-Goals

Reuse the same checkout and downloader. Keep the upstream manifest intact.

## Decisions

Group paths by source URL and project. Check for duplicate destinations,
constrain paths to locked projects and require integrity for each download.
Apply local adaptations last.

## Risks / Trade-offs

Changing a file can invalidate the checkout. Include overlays in its
identity so actions depending on the whole tree observe the change.
