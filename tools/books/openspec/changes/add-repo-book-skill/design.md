## Context

Chapter sources must belong to their chapter package.

## Goals / Non-Goals

Teach reproducible imports without provisioning storage or adding converters.

## Decisions

Use bucket_files for package-local Markdown. Keep optional glossary context
outside the reading order. Reuse the books and rclone examples.

## Risks / Trade-offs

Offline checks cannot prove writer access or translation quality. Require
inspection of the actual edition during an import.
