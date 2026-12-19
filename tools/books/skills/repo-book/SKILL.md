---
name: repo-book
description: >-
  Import a manuscript, store Markdown chapters in the repository S3 bucket,
  translate a book with shared terminology, or add and verify tools/books
  Bazel targets for an original or translated EPUB edition.
---

# Prepare a book

Work from the repository root. Read the consuming project's README,
`tools/books/README.md` and `tools/rclone/README.md`. Follow the repository
workspace and OpenSpec workflow for edits. Use the existing book layout
when updating an edition.

## 1. Get the source

Identify the requested edition, language, author and source revision. Use the
supplied file or fetch the authorized source. Keep the original and
conversion drafts in ignored `out/<task>/` scratch. Record the source reference
and revision without credentials or temporary download links.

Make an ordered list of chapter IDs and titles from the contents, including
any front or back matter. Use stable IDs across languages. Convert each
chapter to UTF-8 CommonMark, keeping headings, paragraph breaks, emphasis
and links. Compare the order, chapter boundaries and samples against the
source, especially after OCR. Resolve missing text and unsupported content
before upload. The EPUB exporter omits raw HTML and rejects Markdown images
and local links outside the edition.

## 2. Store the original chapters

Find the owning project's approved `repo_bucket` writer. For an authorized
upload, set `writer` to its Bazel label and run once per reviewed file.
For example, with a staged first chapter of an English guide, run

```sh
bazel run "$writer" -- "$PWD/out/guide/en/winter.md" --path guide/en/winter.md
```

The writer's package determines the S3 prefix. Record each chapter ID,
language, logical path and the returned `urls` and `sha256` together. Reuse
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
`guide/fr/winter.md`. If future translators need the glossary, store it
separately through the same approved workflow and record its pin with the
translation notes. Keep it out of the edition's chapter list.

## 4. Add and verify the targets

Declare each chapter file with `http_file` in the consumer's
`include.MODULE.bazel` using the rclone README example, a unique repository
name, the returned URL and digest, and a Markdown `downloaded_file_path`.
Run `bazel run //tools/bazel_module:update` when adding an include.

Give each chapter its own package. Materialize the pinned files there with
`bucket_files`. A direct external label in `book_chapter.srcs` fails the
same-package check. For example, in `data/guide/winter/BUILD.bazel` use

```starlark
load("//tools/books:defs.bzl", "book_chapter")
load("//tools/rclone:assets.bzl", "bucket_files")

bucket_files(
    name = "sections",
    files = {"winter.md": "@guide_winter_en//file"},
)

book_chapter(
    name = "winter",
    srcs = ["winter.md"],
    language = "en",
    title = "Winter",
    visibility = ["//data/guide:__pkg__"],
)
```

For French, add a separate output such as `hiver.md` and a `winter_fr` target
in the same package. List generated filenames explicitly. Globs miss them.
Preserve section and chapter order with `# do not sort` in ordered lists.

Follow `tools/books/test/BUILD.bazel` for the parent package. Define a
`book` with metadata and ordered chapter labels and a `book_epub` pointing
to it for each language. Match chapter and book BCP 47 tags. Include each
chapter package once per edition.

Build the manifest and export together, for example
`bazel build //data/guide:guide //data/guide:guide_en` for the README labels.
Inspect the `.book.json` paths and order under `bazel-bin/data/guide/`.
Open the EPUB and check the table of contents, first and last chapters,
translated text and a cross-chapter link. Repeat for each edition and run
`bazel test //tools/books/...`. Report the labels, outputs and any checks
that still depend on bucket access.
