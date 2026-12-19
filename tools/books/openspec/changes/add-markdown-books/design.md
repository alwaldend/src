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
