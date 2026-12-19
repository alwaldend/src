## Why

Authors need a repeatable way to turn Markdown chapters into an ebook while
keeping reading order and metadata reusable across formats.

## What Changes

- Add a `book_chapter` target in each chapter directory for its ordered
  Markdown sections and title.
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
