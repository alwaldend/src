---
title: Books
description: Assemble Markdown chapters and build EPUB editions with Bazel
languages:
  - bzl
  - go
tags:
  - bzl_rules
---

Define a `book_chapter` for each chapter directory. A `book` puts those targets
in reading order for one language. A `book_epub` exports that edition as
`<target>.epub`.

Build the [example](test/BUILD.bazel) in English and French with

```sh
bazel build //tools/books/test:example //tools/books/test:example_fr
```

The files appear in `bazel-bin/tools/books/test/`.

Both rules invoke `//tools/books/cmd/book` from the Bazel execution root.
The `book manifest DRAFT OUTPUT` command resolves chapter titles.
The `book epub MANIFEST OUTPUT MODIFIED` command exports an edition with
the specified UTC modification time.

## Chapter directories

For a book in `data/guide`, one BUILD file can declare every chapter.
Keep each chapter's Markdown sections together in a distinct subdirectory.
Translations can share that directory across editions. Existing packages
per chapter also work. Each section is parsed separately. Use the
`# do not sort` directive for an explicit reading order in `srcs`.

```starlark
# data/guide/BUILD.bazel
load("//tools/books:defs.bzl", "book", "book_chapter", "book_epub")

book_chapter(
    name = "winter",
    srcs = [
        # do not sort
        "winter/frost.md",
        "winter/dawn.md",
    ],
    language = "en",
)

book_chapter(
    name = "winter_fr",
    srcs = ["winter/hiver.md"],
    language = "fr",
)
```

A chapter accepts one or more `.md` or `.markdown` files in its package.
The manifest and EPUB use the same navigation title. An explicit
`book_chapter.title` overrides the first nonempty YAML front matter
`title` across the sections. Otherwise the first nonempty top-level
Markdown H1 wins, followed by the target name. Sections are read in
declared order for each language.

Prefer front matter for new chapters. For example, `winter/frost.md`
can begin with

```markdown
---
title: "Winter: First Frost"
---

The lake froze overnight.
```

The exporter strips leading YAML blocks delimited by `---` lines.
Other metadata stays out of the rendered chapter and the manifest.
Write any visible headings in Markdown. Each chapter produces one XHTML
document regardless of the number of sections.

## Editions and exports

Use a separate set of targets for each translation. The chapters can have
different section boundaries. An explicit chapter language must match the
edition's BCP 47 tag, ignoring case. Omit it for a chapter shared across
languages. The book language defaults to `en`.

```starlark
# Continue in data/guide/BUILD.bazel

book(
    name = "guide",
    author = "A. Writer",
    chapters = [":winter"],
    title = "Field Guide",
)

book_epub(
    name = "guide_en",
    book = ":guide",
)

book(
    name = "guide_fr",
    chapters = [":winter_fr"],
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
