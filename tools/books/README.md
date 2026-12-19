---
title: Books
description: Assemble Markdown chapters and build EPUB editions with Bazel
languages:
  - bzl
  - go
tags:
  - bzl_rules
---

Define a `book_chapter` in each chapter directory. A `book` puts those targets
in reading order for one language. A `book_epub` exports that edition as
`<target>.epub`.

Build the [example](test/BUILD.bazel) in English and French with

```sh
bazel build //tools/books/test:example //tools/books/test:example_fr
```

The files appear in `bazel-bin/tools/books/test/`.

## Chapter directories

For a book in `data/guide`, put the first chapter's Markdown and BUILD file in
`data/guide/winter/`. Each section is parsed separately. Use the
`# do not sort` directive for an explicit reading order in `srcs`.

```starlark
# data/guide/winter/BUILD.bazel
load("//tools/books:defs.bzl", "book_chapter")

book_chapter(
    name = "winter",
    srcs = [
        # do not sort
        "frost.md",
        "dawn.md",
    ],
    language = "en",
    title = "Winter",
    visibility = ["//data/guide:__pkg__"],
)

book_chapter(
    name = "winter_fr",
    srcs = ["hiver.md"],
    language = "fr",
    title = "Hiver",
    visibility = ["//data/guide:__pkg__"],
)
```

A chapter accepts one or more `.md` or `.markdown` files in its package.
The title labels the table of contents and defaults to the target name.
Write any visible headings in Markdown. Each chapter produces one XHTML
document regardless of the number of sections.

## Editions and exports

Use a separate set of targets for each translation. The chapters can have
different section boundaries. An explicit chapter language must match the
edition's BCP 47 tag, ignoring case. Omit it for a chapter shared across
languages. The book language defaults to `en`.

```starlark
# data/guide/BUILD.bazel
load("//tools/books:defs.bzl", "book", "book_epub")

book(
    name = "guide",
    author = "A. Writer",
    chapters = ["//data/guide/winter"],
    title = "Field Guide",
)

book_epub(
    name = "guide_en",
    book = ":guide",
)

book(
    name = "guide_fr",
    chapters = ["//data/guide/winter:winter_fr"],
    language = "fr",
    title = "Guide de terrain",
)

book_epub(
    name = "edition_fr",
    book = ":guide_fr",
)
```

The `book` target writes a `.book.json` manifest with metadata and ordered
source paths relative to the Bazel execution root. Exporters consume
`BookInfo.manifest` and declare `BookInfo.srcs` as inputs. The manifest owns
the order.

Set `book.identifier` to a publication identifier such as an ISBN URN. It
defaults to the SHA-256 digest of the manifest. The EPUB modification time
defaults to `1980-01-01T00:00:00Z` for reproducible builds. Set
`book_epub.modified` to the edition's UTC timestamp when publishing.

## Markdown support

Write UTF-8 CommonMark. Relative links to another section in the same
edition, including links such as `../autumn/a.md#leaves`, resolve inside the
EPUB. Heading fragments follow Goldmark's automatic IDs within each file.
External links are preserved. The exporter runs offline, omits raw HTML,
and rejects Markdown images and links to files outside the edition.

Run `bazel test //tools/books/...` to check assembly and the exported books.
