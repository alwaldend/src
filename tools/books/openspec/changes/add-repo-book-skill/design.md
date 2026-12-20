## Context

Chapter sources must belong to the target package. A single book package
can own multiple chapter directories.

## Goals / Non-Goals

Teach reproducible imports without provisioning storage or adding converters.

## Decisions

Use bucket_files for package-local Markdown. Keep translation glossaries in
source control and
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

Remove site promotions during extraction so translators never need to
reproduce them. Check context before removing a phrase from a paragraph.
Keep source URLs in metadata for traceability.

Retain one uploader, one translator and one independent reviewer across
chapters. Recover from the pins, glossary, scratch notes and last translated
passage after compaction. The reviewer checks every chapter against its
source and verifies fixes before the uploader publishes the batch.
The uploader prepares ahead and owns validation, storage and readback. The translator
works in order on frozen files. Start review on local draft ranges and
reconcile them against the complete validated text before approval.

Start each arrow at the agent responsible for the action. Render the same
source for the book documentation in both themes. Resume from a reader’s
explicit checkpoint and open questions after compaction. Check changed
passages in context and preserve the independent approval gate.

Teach role-specific waits and atomic submissions. Start with shorter
draft ranges for earlier feedback. Use one numbered request per reviewed
revision and measure elapsed handoffs separately from session usage.
