---
name: repo-book
description: >-
  Import a manuscript or web serial, store Markdown chapters in the repository S3 bucket,
  translate a book with shared terminology, or add and verify tools/books
  Bazel targets for an original or translated EPUB edition.
---

# Prepare a book

Work from the repository root. Read the consuming project's README,
`tools/books/README.md` and `tools/rclone/README.md`. Follow the repository
workspace and OpenSpec workflow for edits. Preserve stable chapter IDs
when updating an edition.

## 1. Get the source

Honor an explicit edition or language choice. Otherwise, when several
authorized editions are available, prefer English, then Simplified Chinese
(`zh-Hans`), then other languages or scripts. Use this order to select an
existing source. Translate or convert scripts only when requested.

Identify the edition, language, author and source revision. Use the
supplied file or fetch the authorized source. Keep the original and
conversion drafts in ignored `out/<task>/` scratch. Record the source reference
and revision without credentials or temporary download links. For a live
serial, record the observation date, listed count and last entry URL.

### Web serials

- Inspect the live contents and a chapter before collecting the book. If a
  direct request returns a challenge, try the shared browser. Pause for
  the user to complete any human verification there. Confirm the chapter
  body is visible before continuing. Never save a challenge as a chapter.
- Follow the contents or next links in reading order. Keep a checkpoint
  in scratch with each entry's stable ID, source URL, original title,
  saved file digest and next URL. Keep distinct pages with repeated titles,
  short author notes and afterwords. Stop on a repeated URL or an unexpected
  book change and reconcile with the contents.
- On HTTP 429, respect Retry-After or use bounded backoff and slow down.
  Pause if limits persist. After interruption, check saved files against
  the checkpoint and listing, then resume at the first missing or damaged
  entry. Reuse verified uploads and their receipts.
- Extract the chapter body. Compare samples with the rendered pages before
  removing navigation, adverts or inline promotions. Check the full ordered
  URL list when available, the count and the last page against the recorded
  edition. A missing next link alone cannot establish completeness. Report
  gaps or a changed listing before claiming a complete import.

### Use one S3 directory per chapter

List chapters in reading order, including front and back matter. Give each
entry a stable ID and its own logical S3 directory. Group all languages
and assets under that ID. For example, a guide with two chapters could
use these upload paths.

```text
guide/winter/en.md
guide/winter/fr.md
guide/winter/assets/map.png
guide/autumn/en.md
```

Name each language file by its BCP 47 tag. The writer adds the version
directory and basename. Keep assets separate from Markdown inputs.

Prefer a YAML front matter `title` for newly prepared chapters. Keep
localized titles in their own language files. For example, start
`winter/en.md` with

```markdown
---
title: "Winter: First Frost"
---

The lake froze overnight.
```

Front matter does not appear in the rendered body. Keep visible headings
when the source has them. Existing chapters with an H1 need no rewrite.
Use `book_chapter.title` only for an intentional navigation override. The
first nonempty front matter title in section order otherwise wins, followed
by the first top-level H1 and finally the chapter target name.

Convert each chapter to UTF-8 CommonMark,
keeping headings, paragraph breaks, emphasis and links. Compare the order,
chapter boundaries and samples against the source, especially after OCR.
Resolve missing text and unsupported content before upload.
The EPUB exporter omits raw HTML and rejects Markdown images
and local links outside the edition.

## 2. Store the original chapters

Find the owning project's approved `repo_bucket` writer. For an authorized
upload, set `writer` to its Bazel label and run once per reviewed file.
For example, with a staged first chapter of an English guide, run

```sh
bazel run "$writer" -- "$PWD/out/guide/winter/en.md" --path guide/winter/en.md
```

The writer's package determines the S3 prefix. Record each chapter ID,
language and the returned `path` and `integrity` together. Reuse
verified existing pins for unchanged bytes. Changed bytes get a new hash.
Keep the Markdown in the bucket and the pins in Git.

If upload authority or a project writer is missing, keep the files local,
report the missing prerequisite and use the local repository override in
`tools/rclone/README.md` for a preview. Never borrow another project's writer
or invent a pin. Verify the final build without overrides after publication.

## 3. Translate only when requested

Translate from the pinned original. For recurring terminology, maintain a
shared glossary such as `out/guide/fr/glossary.md`. Record the language pair,
voice, names, preferred terms and context for ambiguous choices. For example,
use “Le Col” for “The Pass” as a place name and “passage” for a crossing.
Read the glossary before each chapter, add reviewed decisions and revisit
earlier chapters when a term changes.

Check for omissions against the original. Update links to translated filenames
and heading fragments. Review names and voice across chapter boundaries.
Repeat the upload and pin process under distinct paths such as
`guide/winter/fr.md`. If future translators need the glossary, store it
separately through the same approved workflow and record its pin with the
translation notes. Keep it out of the edition's chapter list.

## 4. Verify stored Markdown and any requested build targets

For storage alone, verify each uploaded object against its source digest
and confirm the complete ordered inventory. The S3 layout does not require
matching Bazel packages. A single `bucket_files` group can expose all pinned
Markdown files when a Markdown build target is wanted.

For a collection, prefer `rclone.manifest` and one JSON `integrity` map
from package-relative paths to the returned SHA-256 SRI strings. Follow
`tools/rclone/README.md`. Load the index's `FILES` map and select only the
edition's Markdown in reading order. Individual `rclone.file` pins also
work. Run `bazel run //tools/bazel_module:update` when adding an include.

For an edition, prefer one book-level BUILD file. Materialize each chapter's
files in its own subdirectory with `bucket_files`. All sections of a
`book_chapter` must share a directory and belong to its Bazel package.
Direct external labels fail that check. Existing per-chapter packages
also work. For example, in `data/guide/BUILD.bazel` use

```starlark
load("@guide_files//:files.bzl", "FILES")
load("//tools/books:defs.bzl", "book_chapter")
load("//tools/rclone:assets.bzl", "bucket_files")

bucket_files(
    name = "sections",
    files = {"winter/en.md": FILES["winter/en.md"]},
)

book_chapter(
    name = "winter",
    srcs = ["winter/en.md"],
    language = "en",
)
```

For French, add a separate output such as `winter/fr.md` and a `winter_fr` target
in the same package. List generated filenames explicitly. Globs miss them.
Preserve section and chapter order with `# do not sort` in ordered lists.

Follow `tools/books/test/BUILD.bazel` for the edition targets. Define a
`book` with metadata and ordered chapter labels and a `book_epub` pointing
to it for each language. Match chapter and book BCP 47 tags. Include each
chapter directory once per edition.

Build the manifest and export together, for example
`bazel build //data/guide:guide //data/guide:guide_en` for the README labels.
Inspect the `.book.json` paths and order under `bazel-bin/data/guide/`.
Open the EPUB and check the table of contents, first and last chapters,
translated text and a cross-chapter link. Repeat for each edition and run
`bazel test //tools/books/...`. Report the labels, outputs and any checks
that still depend on bucket access.
