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
- Extract the chapter body without site navigation. Remove extraneous ads
  from the original Markdown before translation, including reminders to
  bookmark a domain and promotions embedded in sentences. Check for spaced
  or stylized spellings. TWKAN also inserts the standalone paragraph
  `原文在看！`. Preserve quoted or narrative uses of the same words.
  Compare suspect passages with the rendered page
  and remove only the inserted text. Preserve surrounding prose, dialogue,
  credits and author notes. Keep the source URL in YAML front matter.
  Check both originals and translations for leftover ads before upload.
- Check the full ordered URL list when available, the count and the last
  page against the recorded edition. A missing next link alone cannot
  establish completeness. Report gaps or a changed listing before claiming
  a complete import.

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
Keep chapter Markdown in the bucket and the pins in Git.

If upload authority or a project writer is missing, keep the files local,
report the missing prerequisite and use the local repository override in
`tools/rclone/README.md` for a preview. Never borrow another project's writer
or invent a pin. Verify the final build without overrides after publication.

## 3. Translate only when requested

Translate from the pinned original. For recurring terminology, maintain a
shared `glossary.md` in source control alongside the book’s BUILD file.
Keep it out of S3 and the edition’s chapter list. Record the language pair,
voice, names, preferred terms and context for ambiguous choices. For example,
use “Le Col” for “The Pass” as a place name and “passage” for a crossing.
Read the glossary for voice and conventions at startup. Use the matching
rows returned with each range. Record Chinese nicknames in the usage
column. Those with at least two Han characters can bring the full name
into view. Look up only missing or ambiguous context. Revisit earlier
chapters when a term changes.

### Continue a long translation

With delegation authorized, keep one persistent uploader, one persistent
translator and one independent bilingual reviewer for the book. Reuse
all three across batches, fixes and compaction. Each works in entry order.
Overlap their work without splitting translation across agents. The parent
handles setup, exceptional decisions and delivery. Keep routine progress
to five-entry checkpoints without waiting for acknowledgement.

See the [agent responsibilities](references/translation.mmd) for who extracts,
translates, reviews and publishes each chapter.

Use the [book commands](../../README.md#sequential-translation) from the
repository root with one package, language pair and workspace. The uploader
builds the local CLI once. Keep storage credentials, fetch diagnostics,
writer receipts and build logs out of the other agents’ contexts.

- On startup or recovery, use `book status` with the reading duplicate map.
  Resume prepared sources, unfinished drafts, outstanding findings and
  approvals by ID. Reuse the workspace and preserve previous work. Keep
  brief continuity notes and open questions in `notes.md`. Exchange IDs,
  block ranges and actionable findings directly. Use local files to track
  routine progress. Avoid repeated polling and per-entry parent handoffs.
- Let `next --wait` block inside a single tool call. Give the outer call
  slightly longer than the CLI timeout. In Codex, for a three-minute wait,
  use `// @exec: {"yield_time_ms": 190000}` and await any returned shell
  session with `write_stdin` inside that same call. Reuse this helper for
  checkpoints. Resume with plain `next` after a timeout.
- **Uploader.** Build the pinned inputs and preview the requested range
  with `book normalize --limit N`. Inspect the scan for missing or
  scrambled paragraphs, isolated digits, Latin fragments, substitutions,
  ads, punctuation and overlapping chapters. Verify suspect passages
  against a readable witness and surrounding entries. Never invent
  dialogue or a pause. Preserve uncertain text and record the question.
  Mark notes with `kind: author-note`. Keep both URLs for a replacement
  edition. Record a durable source reference and block number for restored
  dialogue, and identify any contextual repairs. Prepare the first clean
  source immediately, then keep three to five entries ahead within the
  requested range. Use explicit IDs with
  `book prepare --entry ID`, adding `--input PATH` for the reviewed
  normalization preview or corrected original. Inspect the staged diff.
  Freeze the source before handoff. Leave original and translation
  publication together until approval. Use standalone `replace` or
  `normalize --accept` for a source-only publication.
  Use `book next --role uploader --wait 3m` for each submission.
  It validates the current draft and stages clean pairs. Resolve reported
  findings before `validate --entry ID --accept`. Use `--hints` when needed.
  Acceptance summarizes an unchanged report. Inspect any fresh diagnostics
  before continuing.
  Send only unresolved questions. Revalidate edits in either language.
- **Translator.** Start or recover with `book next --role translator --wait 3m`.
  Use the returned source range, glossary, recent notes and previous endings.
  Translate repeated headings and notes.
  Send the next Markdown chunk on stdin to `book advance --at TOKEN` in one
  call, using its latest `Advance` token. Include a localized title and optional
  author only at the start. Keep one paragraph per source block. Try 125 blocks,
  fewer for dense passages. Apply reviewed corrections in that same call with
  repeated `--fix 'TOKEN=replacement'` arguments using each returned `Fix`
  token for the exact wording requested. For fixes alone omit
  `--at` and stdin. The command shares partial work, submits complete drafts
  and returns open findings with the next range. Continue immediately.
  Reserve manual `submit` for separately edited drafts and recovery.
- **Reviewer.** Start or resume with `book next --role reviewer --wait 3m`.
  After reading every block through N, add `--entry ID --checkpoint`
  with the exact last `Through N` line to save and wait in one call.
  Include repeated `--finding 'block=correction'` arguments as needed.
  Follow the returned entry ID, which can change after any checkpoint.
  Read ahead while earlier edits are in progress. Revisit earlier
  revisions as soon as the command returns them. Approve in order.
  Keep unresolved blocks and continuity questions in scratch. Check
  changes with neighbors and all unread text before advancing. If an edit
  races your checkpoint, reassess skipped findings on the revision. Follow
  the README for stale reads. For a validated pair send one
  `book review --entry ID --request FINGERPRINT` with repeated
  `--finding 'block=correction'` arguments. Interrupt only for consequential
  errors.
  Check every heading, paragraph and transition, including omissions,
  additions, speaker, tone, names, idioms, negation, numbers and links.
  At `book review --entry ID`, reconcile all reviewed text with the
  validated pair. After translator fixes and revalidation, recheck every
  change in context. Reread if coverage is uncertain. Only the reviewer
  may run `book review --entry ID --approve FINGERPRINT` using the exact
  inspected fingerprint and matching complete checkpoint. Use
  `--full-read` only to attest a complete independent read of that
  validated pair. Never automate this decision. If independent
  review is unavailable, preserve the drafts and report the blocker.
- **Parent.** Measure batches with `book stats --entry FIRST --limit N`.
  Compare observed drafting rates by range. Record translator start
  and explicit pauses separately. For batch throughput use that start
  through the last bilingual approval, subtracting pauses. The CLI's
  observed span can include earlier preparation.
  Review and upload can overlap drafting. Include dedicated role sessions
  when available. Report missing usage and separate cached input.
- Route later source issues to the uploader. Pause that entry, restage
  explicitly with `prepare --entry ID --input PATH`, preserve the draft,
  reconcile changed alignments, revalidate and obtain fresh approval.
  Apply the same review to revisions of published pairs.
- **Uploader only.** Own the project writer, manifest, publication,
  managed readback and packaging. Resolve language findings with the
  translator and reviewer before accepting batch diagnostics.
- Every ten entries and at the end of a partial batch, use
  `book validate --batch`. Check repeated passages, character relationships,
  voice, terminology and narrative continuity across boundaries. Revisit
  earlier chapters affected by glossary changes. Inspect grouped overlap ranges against both originals.
  Keep both pins and record only confirmed duplicate stories in the
  package’s reading order. A repeated title is insufficient. Counts cannot establish
  fidelity. Resolve new findings with `book validate --batch --accept` after
  review. Recheck the batch after glossary or draft changes. Require
  approval of every current pair before the first upload. Publish only when authorized, using
  `book publish` with the approved writer and verifying the resulting
  pins through the managed reader. For individual pins use section 2.
- Every fifty entries and at delivery, rebuild and inspect the EPUB.
  Run `book verify` on both built archives.
  For filtered books use the generated `--duplicates` map when verifying
  and packaging. Verify all pairs remain in the ZIP. Avoid
  rebuilding the whole book per chapter.
- Report progress every five completed entries, on blockers and at delivery.
  Use `book status` for translated and published counts, next ID, words,
  pending findings and separate manual questions. At delivery use
  `book package --target-epub PATH` for the verified reader copies, then check the edition
  as below. Keep notes and glossary out of the chapter list and S3.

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
