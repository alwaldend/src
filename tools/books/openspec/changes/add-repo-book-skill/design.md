## Context

Chapter sources must belong to the target package. A single book package
can own multiple chapter directories.

## Goals / Non-Goals

Teach reproducible imports without provisioning storage or adding converters.

## Decisions

Use bucket_files for package-local Markdown. Keep optional glossary context
outside the reading order. Reuse the books and rclone examples.

## Risks / Trade-offs

Offline checks cannot prove writer access or translation quality. Require
inspection of the actual edition during an import.

## Web serials

A live import needed human verification twice and paused on a rate limit.
Two consecutive entries shared a chapter number. Checkpoint source URLs
and reading positions independently of titles so a resumed import can
detect gaps without dropping author notes or merging distinct chapters.

Choose an explicitly requested edition first. Otherwise, prefer available
English, then Simplified Chinese, then other editions. This choice never
requires a new translation.

Prefer localized Markdown title front matter when preparing new chapters.
Use existing H1s without republishing unchanged text. Keep checksums together
in a package-relative JSON integrity map.
