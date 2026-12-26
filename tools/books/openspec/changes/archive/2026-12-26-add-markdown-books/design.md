## Context

Bazel already provides a pinned Go toolchain and Goldmark. The first exporter
needs a precise chapter order and a way to reference each source in its sandbox.

## Goals / Non-Goals

Keep the manuscript reusable and the export offline. Start with text chapters.
Additional formats, embedded media and publication workflows are outside this
change.

## Decisions

- Give each chapter a source directory and a target that orders its Markdown
  sections. Identify directories by package-relative source paths across
  source and generated files. Several chapters can share a Bazel package. Books can share chapters and choose their own reading order.
- Use separate targets of the same rules for translations so an edition can
  change titles and section boundaries without duplicating the rule API.
- Give `book` a manifest and a provider carrying the manifest and its inputs.
  A concatenated Markdown file would lose chapter boundaries and relative paths.
- Use Goldmark's XHTML output and Go's ZIP writer to avoid a host converter.
  Derive navigation and spine from the same ordered sequence. Use explicit
  publication metadata and stable defaults to avoid reading the build clock.

## Risks / Trade-offs

- Relative links can break when files move inside the EPUB. Resolve links
  between declared chapters and report unsupported resources.
- A valid ZIP can still be unreadable. Test the built archive through its
  container, package, navigation and content documents.

## Chapter titles

The manifest action reads declared Markdown files at execution time.
It resolves a navigation title before exporters see the manifest. The same
section reader removes the leading YAML block before Markdown rendering.

## Book command

Both Bazel actions use the same book executable. The `manifest` subcommand
resolves the draft and the `epub` subcommand consumes the final manifest.

## Translation

Use sorted source paths in the integrity map for identity. Keep prose,
review notes and resumable preparation in scratch. Bind prepared translations
to the source digest and previous target pin. A changed draft invalidates its
review. Publish only validated bytes through the owner’s writer, checking
each receipt and saving each successful pin before the next upload.
Deterministic checks flag passages for a translator to review. Only a
bilingual reader can decide whether the meaning and voice are faithful.

## Source and review lifecycle

Preview legacy attribution cleanup before translation. Require explicit
writer selection and acceptance for publication. Preserve existing metadata
and narrative text. Reuse verified writer receipts and rebuild the pinned
inputs after publication. Stage reviewed source edits locally for new translations. A review applies to one snapshot of the
source, draft and findings. Keep open questions separate from generated
diagnostics. Use the existing EPUB renderer to compare each chapter with
the materialized edition and check the archive’s navigation and spine.

Separate the uploader's validation from the bilingual reader's approval.
Pin the latter to the exact staged pair and its original manifest state.
The CLI can check that snapshot. The uploader prepares and publishes while both readers work locally.
For new and existing pairs, review corrections together and commit both pins
only after verifying all required writer receipts. An author-note marker
in chapter metadata takes precedence over guessing from a heading.

A local source receipt binds the prepared Markdown to the original pins
and correction mode. Include the staged source digest in pending and
accepted diagnostics, even if the manifest has not changed. Compare
numbered draft ranges in order. A bounded local wait returns as soon as
the first unread block appears so short chunks do not delay review. Match prefix
digests across appends and against the final validated pair to detect edits
to previously read prose. Only full review can approve publication.
Use the expected corrected source and translation pins in the batch key
so the same batch can resume after publishing a complete pair.

The reviewer explicitly saves a local prefix after reading it. Reuse
the existing Through digest and original pins to check the snapshot.
On resume compare the saved English blocks with the current draft and
show edits with adjacent context before the unread range. Keep pending
questions in notes. Neither display nor checkpointing grants approval.
Optional language hints stay separate from outstanding findings.

Use one local submission receipt per entry, keyed like validation findings.
Each role waits on the existing files. Stage automatically only after a
clean validation of that submission. Bind numbered corrections to the
validated fingerprint. Require a matching final checkpoint or explicit
full reading in addition to the independent approval decision. Use local
file timestamps and optional session counter deltas to measure handoffs.
