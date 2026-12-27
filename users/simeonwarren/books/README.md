---
title: Books
description: Books and book data
tags:
  - books
---

## Books

{{< alwaldend/docs_misc_books >}}

## Corpse Retriever Markdown

With repository bucket access, run
`bazel build //users/simeonwarren/books/corpse_retriever`.
The original Traditional Chinese files appear under
`bazel-bin/users/simeonwarren/books/corpse_retriever/<entry>/zh-Hant.md`.
Read directories in numeric order to include author notes and repeated
chapter titles. Each chapter can hold additional languages and assets.
Build `//users/simeonwarren/books/corpse_retriever:epub` for the EPUB.

The English archive covers the first 605 entries, through Chapter 558. Build
`//users/simeonwarren/books/corpse_retriever:english` for the corresponding
`<entry>/en.md` files or `//users/simeonwarren/books/corpse_retriever:epub_en`
for the English EPUB. Both languages keep the source URL in YAML front
matter for these entries. See the [translation glossary](corpse_retriever/glossary.md)
for names and recurring terms.

Both reading editions omit entry 37, a second version of entry 36. They
retain entry 38, the distinct story also titled “Chapter 37”, and the
author’s notes at entries 30, 65, 70, 78, 95, 99, 136, 160, 170, 191, 203, 206,
214, 224, 240, 250, 303, 316, 321, 335, 354, 369, 372, 380, 386, 392, 399,
408, 411, 415, 420, 431, 444, 463, 469, 483, 489, 499, 532, 543, 564, 567,
574, 580, 593, 597 and 604.
The EPUBs contain 811 Chinese and 604 English entries. The full Markdown targets and
bilingual ZIP preserve both versions.
For [verification and packaging](../../../tools/books/README.md#verify-and-export)
build `//users/simeonwarren/books/corpse_retriever:duplicates` and pass
its `duplicates.json` with `--duplicates`.
Use the same map with `book status` for the reading edition’s word count.
The [translation workflow](../../../tools/books/README.md#sequential-translation)
uses one sequential translator and one independent reviewer. The book CLI
handles staging, validation and publication. A source editor checks damaged passages.

Entries 33–36 use [UU看書](https://uukanshu.cc/book/25060/) to repair
scrambled paragraphs and names. Entries 441–605 use
[SJKS88](https://www.sjks88.com/ds/51260/) to restore missing text.
Both languages credit the corresponding edition entry in `source` and
retain the original TWKAN URL in `original_source`.

Entries 55, 57, 61, 65, 68, 69 and 71–440 retain the TWKAN edition with
local corrections where needed. The notes from entry 65 onward
carry `kind: author-note` so translation can resume from the preceding story.

## Book data

{{< readfile file="books.toml" code="true" >}}

## Author data

{{< readfile file="authors.toml" code="true" >}}
