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
Start with the voice guidance and matching glossary rows in the CLI
handoff. Record Chinese nicknames in the usage
column. Those with at least two Han characters can bring the full name
into view. Look up only missing or ambiguous context. Revisit earlier
chapters when a term changes.

### Continue a long translation

With delegation authorized, start each new batch with fresh contexts for
one sequential translator and one independent bilingual reviewer. Keep the
same two readers through all entries, fixes and compactions in that batch.
Reuse the local workspace. Start a source editor when originals need
checking or repair. The [actor diagram](references/translation.mmd) shows the
handoffs. Use the [book commands](../../README.md#sequential-translation)
for flags, recovery and examples.

- **Parent.** Build the CLI and pinned inputs once. For a benchmark record
  the UTC start before source preparation. Use `book status`
  with the reading duplicate map to resume. Keep credentials, writer
  receipts and build logs out of the readers’ contexts. Use
  `book normalize --limit N` to scan the requested range. Count author
  notes separately when the request specifies numbered chapters.
  Give readers their role, CLI path, language pair, workspace, entry bounds
  and any unresolved decisions. Build the writer launcher ahead of time.
  Keep pins and the shared glossary stable while readers are active.
  Give both readers the same short editorial criteria at startup and
  after compaction. Preserve deliberate repetitions, pauses and voice.
  Correct shifts in meaning, inconsistent references and distracting
  English. Leave interchangeable wording alone.
  Publish separately reviewed revisions before
  launching them or after the last sample, then rebuild and revalidate
  the batch against the updated manifest. In Codex use `fork_turns="none"` and a
  short task. Keep the coordinator’s transcript out of both contexts.
- **Source editor.** Inspect the previews against the originals. Check
  missing and scrambled passages, isolated digits, stray Latin fragments,
  substitutions, ads, punctuation and overlaps. Check damage against
  surrounding entries and a readable witness. Preserve uncertain text and
  record the question. Never invent dialogue or a pause. Mark notes with
  `kind: author-note`. When another edition supplies text, put its entry
  URL in `source` and the initial URL in `original_source`. Verify both
  credits in each language, including published revisions. Inspect
  Traditional Chinese spelling prompts in context. Protect names, titles
  and terms such as 里程 and 鄉里. Avoid blanket conversion. Record
  block numbers, witness URLs for restorations and any contextual repairs.
  Keep deliberate overrides separate from generated previews. For a
  damaged edition, compare each affected chapter in full against a second
  readable text before release, even when the scan is quiet. Distinguish
  edition variants from damage. Save the extracted comparison text, URL,
  digest and paragraph alignment in ignored batch scratch. Map joins,
  splits and missing passages. Compare the positions of standalone
  ellipses, scene breaks and author dividers before stripping punctuation.
  Check adjacent speakers, locations and action on both sides. Record
  why a differing mark is an omission, an insertion or an edition variant.
  Run [`book separators`](../../README.md#freeze-each-local-source) on
  the aligned files and repeat with `--decisions FILE` to check every reason.
  Identify repaired blocks in the handoff. Verify that another reader
  can reproduce a repair from those files without the editor's session.
  Keep this evidence out of Git and S3.
  Flag missing evidence and unresolved
  passages for the operator before handing off that entry.
- **Parent.** Release the first verified entries promptly. Refill a rolling
  buffer of three to five verified entries as the translator consumes them
  using `book prepare --stage --entry FIRST --limit N`.
  Pass `--input DIR` for overrides. Check the staged diff and freeze each
  reference. For later damage, pause the affected entry, alert both readers,
  preserve drafts and restage with `prepare --entry ID --input PATH`.
  Add `--local-repair` only after confirming unchanged alignment and
  strictly local meaning. Check the returned scope. For moved passages,
  story-wide implications or uncertainty, use ordinary preparation and
  reread in full. Retry interrupted repairs with identical inputs. Revisit
  unresolved messages in the local corrections receipt against the new
  paragraphs. Reconcile alignment, refresh briefs and resubmit for
  fresh validation and independent approval. Use standalone `replace` or
  `normalize --accept` for source-only
  publication. Keep paired repairs together through publication.
- **Both readers.** Keep durable terminology, relationships and voice in
  the book glossary. Record pronouns alongside aliases and the specific
  identity or viewpoint they apply to. When a decision changes, use
  `book concordance` with the name and its variants across the current
  batch, including earlier approved entries. Read surrounding sentences
  for pronouns. Distinguish different referents before requesting fixes.
  Check relevant earlier publications and report out-of-scope issues.
  Keep current events and unresolved references in
  scratch `arc.md`, one summary per entry and open `- [ ]` questions in
  `notes.md`, and range-specific advice in the entry’s `brief.md`. Exchange
  text and findings through the CLI. Reserve messages for exceptions and
  milestones. Let `--wait 3m` block inside a single tool call.
  For a sampled batch starting at the first unpublished entry, pass
  `--through-entry LAST` on every translator `next`, `advance` and
  `review --next` call. Resume after `No work`. Stop on `Batch complete`.
  In Codex, for a three-minute wait,
  use `// @exec: {"yield_time_ms": 190000}` and await any returned shell
  session with `write_stdin` inside that call. Resume saved work after
  timeout or compaction. Resume from the CLI checkpoint and matching
  passages. Avoid replaying full notes, chapters or earlier tool output
  unless coverage or meaning is uncertain.
- **Reviewer before drafting.** Use `book preview --context --entry FIRST
--limit N` on the first staged group for continuity, opening terms and
  previous endings. Omit `--context` for later previews. Check likely new
  names, titles, idioms, relationships, speaker ambiguity and suspicious
  text in context. Include phrases repeated across the staged group.
  Record recurring decisions early as matching Markdown glossary rows in
  `$work/provisional/FIRST.md` where FIRST is the first unpublished ID.
  The reviewer owns this advisory file. Prefer one source per row. Repeat
  the target for each alias in a parallel list. Keep scene-specific advice
  in the source-bound brief. Prioritize available bilingual work.
- **Translator.** Start or recover with `book next --role translator --wait 3m`.
  Use the supplied glossary, earlier bilingual examples and endings first.
  One historical example may cover several speakers. Bundle unresolved
  names, aliases and titles in one bounded `concordance` search with
  repeated `--term` flags.
  Translate in order,
  including repeated headings and author notes. Keep one paragraph per
  source block. Preserve scene breaks and author dividers as visible
  paragraphs. When a written distinction disappears in speech, preserve
  when the reader can notice it and what each speaker actually knows.
  Send Markdown on stdin to `book advance --at TOKEN`, using
  the latest `Advance` token. Include a localized title and optional author
  only at the start. An omitted credit can inherit the same source author's
  verified translation. Give new or changed credits explicitly.
  Try 125 blocks, fewer for dense passages. Bundle
  corrections with the next range using repeated `--fix 'TOKEN=replacement'`
  arguments from the returned `Fix` tokens. For corrections alone omit
  `--at` and stdin. Reuse an unchanged range. Continue drafting immediately.
  After the last submission, use `next --role translator --wait 3m` for
  late requests. Keep listening through final approval and the blind check
  when enabled. Resume the CLI wait after a timeout or correction. Waiting
  on agent messages alone misses queued corrections.
  Reserve manual `submit` for separately edited drafts and recovery.
- **Reviewer during drafting.** Start or recover with `book review --next --wait 3m`.
  After interruption, add `--recover` for the last unconfirmed display.
  Confirm its exact checkpoint only if you read it all and retained the
  findings. Otherwise omit `--recover` and reread it. Check localized
  author credits and make sure speaker changes remain clear, especially
  in multi-person dialogue with omitted labels. Trace each turn back to
  its named source speaker when a third person joins or returns. Check
  homophones, written names and wordplay against the eventual reveal.
  Read every heading, paragraph and transition for omissions, additions,
  speaker, tone, names, idioms, negation, numbers and links. Attach the
  exact last `Through N` line via `--entry ID --checkpoint` and repeated
  `--finding 'block=correction'` arguments as needed. Use zero for the
  title. Send fidelity and continuity problems promptly. Bundle stylistic
  improvements with the range's findings and avoid separate rounds for
  interchangeable wording. When measuring a run, tally distinct requests
  by entry. Count meaning, omissions and speakers under fidelity, recurring
  terms and references under continuity, and English fluency under style.
  Retain a short example for each category across compactions.
  Follow the returned entry and read ahead.
  Inspect changed source and target passages with their neighbors and all
  unread blocks. Reuse verified coverage elsewhere. Look up only missing
  context. Reassess skipped findings on concurrent edits. Reread
  when coverage is uncertain. After a complete checkpoint, inspect the
  validated metadata and every diagnostic. With the same `review --next`
  command and `--entry ID`, use `--request DECISION` with findings or
  `--approve DECISION` for the exact inspected pair in order. Only the
  independent reviewer may approve. Never automate the decision.
  Recheck every revision, including published pairs. If independent
  review is unavailable, preserve the drafts and report the blocker.
- **Independent reviewer for published revisions.** For a published spelling or
  attribution fix, use [`compare --prior-work`](../../README.md#manual-recovery-and-published-revisions)
  only with verified earlier approval, unchanged translation and aligned
  paragraphs. Inspect the headers, every edit with its neighbors and
  all new findings. Checkpoint and approve the new pair explicitly.
  Reread in full for any wider impact or uncertain coverage.
- **Blind reader for benchmarks.** Start a fresh reader when drafting starts.
  Run `book sample --entry FIRST --limit COUNT --wait 3m` for the full batch.
  Compare each returned sample immediately, without earlier findings or
  performance data. Use the accompanying source neighbors. For more
  context consult only that entry's frozen `source.md` and relevant
  glossary terms. A published original may predate local repairs.
  Never open other target passages or reviewer notes. Pass
  `--checked TOKEN` only after verifying the sample.
  For a problem, use `--flag TOKEN --finding 'BLOCK=problem'` instead of
  confirming. Continue with the returned sample. Recheck after a dismissal
  or a new approval. Read every additional changed pair alongside the
  benchmark. Keep the two counts separate. Escalate unresolved
  disagreements to the operator.
- **Reviewer during blind checks.** Keep `review --next --wait 3m` active
  through the last sample. For an `Objection`, inspect the displayed pairs
  and neighbors. Use `review --entry ID --reopen --request TOKEN` with
  numbered findings to send corrections, or `review --entry ID --dismiss TOKEN`
  for a false alarm. Return to the queue. An independent sample supplements
  full bilingual review.
- **Parent at delivery.** Every ten entries and at the end, run
  `book validate --batch`. Check overlap ranges against both originals,
  voice, terminology, relationships and continuity. Keep both pins and
  exclude only confirmed duplicate stories from reading order. Revisit
  earlier chapters affected by glossary changes. Reconcile provisional
  rows with the book glossary before final validation. Confirm that each
  recurring correction was checked across the batch and that any
  revisions were independently reread. Verify each approval matches
  the current pair. Inspect new findings before `book validate --batch
--accept`. After any late fix require fresh
  independent approval and repeat batch validation. For a benchmark verify
  `Samples checked: COUNT/COUNT` for the current pairs before uploading.
- Require approval of every current pair before the first upload. Publish
  only when authorized with `book publish --entry FIRST --limit COUNT`
  and the owning writer. Add `--require-samples` for benchmarks. Use the same
  bounds and flags on retry, including any pinned prefix. A partial batch
  check cannot release the whole group. Rebuild both languages and run
  `book readback --entry FIRST --limit COUNT`.
  Run repository formatting once pins and glossary are final. Overlap it
  with export verification when safe. Recheck any changed inputs.
  For individual pins use section 2. Every fifty entries and at delivery,
  rebuild and inspect both EPUBs with `book verify`. Pass the generated
  `--duplicates` map when applicable. Run `book package --target-epub PATH`
  and verify all pairs remain in the ZIP. Keep notes and glossary out of
  the chapter list and S3.
- Report progress every five entries, blockers and delivery. Use
  `book status` for counts, next ID, findings and separate manual questions.
  Use `book stats --entry FIRST --limit N` for observed range rates and
  superseded drafts. Report translator start through last approval less
  explicit pauses separately from source preparation through verified
  delivery. Use `--start-time` and `--end-time` for the full window.
  Include coordinator, source editor, readers and blind assessment usage
  by role. Use unique local request records including compactions. Label
  legacy counters and disclose missing data and mixed sessions. Separate
  first approval from latest approval. Show drafting through the last
  initial submission, final review through the latest approval anywhere
  in the batch and post-approval time through verified delivery.
  Separate correction requests, retries, distinct edited positions, title
  changes and repeated displays. Check superseded revisions and state
  history coverage.
  Report measured compaction time and coverage, blind finding to reviewer
  decision time, and uncached input per 1,000 delivered words. Keep waits
  separate from other calls. Count reopened entries and repeated reading.
  Avoid adding overlapping durations to elapsed time.
  Use the [session metrics](../../README.md#measure-local-handoffs) to count
  executions containing searches, including helper calls. Report how
  they were recognized and any gaps. Separate execution time from long
  response intervals and compactions. During long runs compare category
  rates per 10,000 English words every ten numbered chapters. Check
  examples if rates shift. Match slow responses to drafting ranges and
  timed compactions before attributing delays.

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
