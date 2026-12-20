## Why

Authors need a repeatable way to turn Markdown chapters into an ebook while
keeping reading order and metadata reusable across formats.

## What Changes

- Support sequential translation, validation, progress and publication in the book command.
- Give each `book_chapter` an ordered set of Markdown sections in one
  directory. Allow multiple chapter directories under one BUILD file.
- Resolve navigation titles from overrides, front matter, Markdown H1s or
  target names during manifest generation.
- Add a `book` rule for an ordered list of chapter targets and book metadata.
- Add a `book_epub` rule to render it as a navigable EPUB.

## Capabilities

### New Capabilities

- `markdown-books` covers book assembly and EPUB export in Bazel.

### Modified Capabilities

None.

## Impact

The new `//tools/books` package reuses the repository's Go toolchain and
Goldmark dependency. Existing documents and build targets remain unchanged.
