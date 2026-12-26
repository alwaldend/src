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

## Sequential translation

![The uploader extracts chapter text, removes ads and stores the originals in S3. The translator and reviewer exchange drafts and corrections locally. The uploader publishes translations to S3 after independent approval.](assets/translation.svg)

Keep one uploader, one translator and one independent bilingual reviewer
across batches. Only the uploader builds and fetches inputs, repairs
originals, runs validation, publishes through the authorized writer and verifies readback.
The translator owns prose, glossary and continuity. The reviewer owns
bilingual approval. Each works in order. While the translator drafts
one entry, the uploader can prepare the next three to five and the reviewer
can read completed paragraphs.

Use stable `<entry>/<language>.md` paths in the package’s `files.json`
integrity map. Sortable entry IDs define order, including author notes and
repeated headings. To resume Corpse Retriever in Bash from the repository
root, build the published inputs and preview the next batch.

```bash
pkg=users/simeonwarren/books/corpse_retriever
pair=(--book "$pkg" --from zh-Hant --to en)
bazel build //tools/books/cmd/book "//$pkg" "//$pkg:english" "//$pkg:duplicates"
book="$PWD/bazel-bin/tools/books/cmd/book/book_/book"
reading=(--duplicates "bazel-bin/$pkg/duplicates.json")
bazel run //tools/books/cmd/book -- status "${pair[@]}" "${reading[@]}"
bazel run //tools/books/cmd/book -- normalize "${pair[@]}" --limit 10
```

The workspace defaults to `out/translation/<package>/<from>-<to>/`. Pass
the same `--work` to each command if overriding it. Reuse this workspace
across batches and restarts. Keep a short continuity
summary and manual questions as `- [ ]` items in its `notes.md`. Status
reports these separately from pending validation findings and drafts
that need checking. Published progress comes from pins. The archive count
includes all translated entries, including validated local drafts. The
reading count uses the same text as the combined Markdown, excluding
the specified duplicates and repeated numeric headings. Both count
whitespace-separated Markdown body tokens and report unavailable copies.
Omit `--duplicates` for books without exclusions.

All three roles can invoke the built `"$book"` directly from
the repository root with the arguments following the Bazel separator
`--` in the examples. This avoids a Bazel invocation per local
handoff. Use the executable path reported by the build for your platform.

### Review originals before preparing drafts

Run `bazel run //tools/books/cmd/book -- scan "${pair[@]}"` for a read-only
inventory. With `--limit N` the report covers the next N untranslated entries
and uses earlier sources for comparison. The preview step runs this check
automatically. Inspect every suspect passage before uploading any original.
Check chapter boundaries, isolated digits, stray Latin fragments, broken
punctuation, known character substitutions and shared paragraphs against
a readable edition. Repair the original before aligning paragraphs.
Mark author notes with `kind: author-note` in the original's YAML front
matter, including notes with a title such as a request for votes. These heuristics cannot
verify paragraph order or establish that a chapter is intact.

Compare each preview in `originals/<entry>/` against the pinned source.
Normalization moves legacy linked book and author credits into YAML,
removes exact title echoes after legacy credits, strips recognized standalone or bracketed domain reminders and stops
on ambiguous ads. Resolve ambiguous text against the source before
continuing. Skip publication when the originals already match.

For translation, pass a reviewed preview or a corrected copy to
`prepare` below. The uploader can defer both uploads until the pair passes
review. For a separate source-only cleanup, use the owning upload target.
The following example generates a writer launcher and publishes only
unchanged previews. Rebuild the originals to read back the new pins.

```bash
mkdir -p out/translation
writer="$PWD/out/translation/books-writer"
bazel run --script_path="$writer" //users/simeonwarren/books:upload
bazel run //tools/books/cmd/book -- normalize "${pair[@]}" --limit 10 --accept --writer "$writer"
bazel build "//$pkg"
```

The writer checks every preview against the current source revision and
expected output before the first upload. Verified previews move to a
`.published` file. Regenerate a stale preview and inspect the new diff.

### Publish a source-only replacement or revise a published pair

For an untranslated entry, prepare corrected Markdown in scratch with the
same title and author and a public `source` URL in YAML. Confirm its identity
against the surrounding chapters. The preview retains the initial URL in
`original_source` when the replacement comes from another edition. Inspect
the preview before the authorized writer step. Rebuild and prepare again
after publication.

```bash
correction=(--entry "$id" --input "$corrected_markdown")
bazel run //tools/books/cmd/book -- replace "${pair[@]}" "${correction[@]}"
bazel run //tools/books/cmd/book -- replace "${pair[@]}" "${correction[@]}" --accept --writer "$writer"
bazel build "//$pkg"
```

For an already published pair, use `prepare --entry "$id" --input "$corrected_markdown"`
in a fresh revision workspace. This stages the corrected original alongside
the previous translation. Update the translation and follow the validation
and bilingual review steps below with the same `--entry` and `--work`.
Use `publish --entry "$id" --writer "$writer"` for this revision. The
manifest changes only once both files have verified pins. If interrupted,
check the manifest before resuming the same pair.

### Freeze each local source

The uploader selects explicit IDs within the requested range. Use the
first command for an unchanged source or the second for a correction,
including a reviewed normalization preview. Use a separate file for
edits to a preview. Both commands preserve existing drafts.

```bash
"$book" prepare "${pair[@]}" --entry "$id"
"$book" prepare "${pair[@]}" --entry "$id" --input "$corrected_markdown"
```

Check the staged source against the original before handing it off.
`status` lists prepared IDs separately from validated drafts. Keep the
reference frozen. If a repair is necessary, notify both readers and
repeat the second command. A changed reference invalidates existing
validation and approval. Reconcile the draft and repeat both checks.
The uploader publishes the corrected source with the translation after
batch review. Both pins are recorded together after receipt verification.

### Translate and check each entry

Run each role in its own session. Without `--entry`, `next` follows
unpublished entries in order and stops at the first preparation gap.
Limit preparation to the requested range. Use `--entry` for a specific
handoff or revision. Without a wait the command returns immediately.
A timeout leaves saved progress intact. Restart after a pin change.

Start or resume with `next`. The translator gets up to 125 numbered source
blocks, matching glossary rows and an `Advance` token for the exact position.
For Chinese sources, a name or phrase of two or more Han characters
in the third (usage) column can also bring a row into view. These matches
provide context. Only the source and target columns drive terminology checks.
Use `--limit` to change the size of the **next** range. At chapter boundaries
the command includes the previous ending, plus the preceding narrative ending
after a note. Keep one summary per line in `notes.md`. The last three lines and
all open questions are shown at a new entry or on recovery. Consult the full
notes and glossary for indirect references.

```bash
"$book" next "${pair[@]}" --role translator --wait 3m
```

Pass the value following `Advance: ` as `$at`. Send just the new paragraphs on
stdin, separated by blank lines without the block numbers. Include a localized
H1 or YAML title and optional author on the first chunk only. Validation
carries over provenance and entry kind. For example, a two-block opening
could use

```bash
"$book" advance "${pair[@]}" --at "$at" <<'MARKDOWN'
# The Crossing

The boat came ashore.

Little Yuan jumped out.
MARKDOWN
```

Each call atomically replaces the draft, shares unfinished work or submits a
complete revision for uploader validation, then returns open corrections
and the next available range. Use the new token each time. Keep translating
while the reviewer reads. Include explicit corrections with the next chunk
using repeated `--fix "$fix=replacement"` arguments. Set `$fix` to the
value following `Fix: ` for that request. It identifies the entry, block
and reviewed wording, so edits elsewhere do not invalidate it. Block zero
is the title. Each replacement is a single line. To apply only corrections,
omit `--at` and stdin.

```bash
"$book" advance "${pair[@]}" --fix "$fix=Little Yuan leaped ashore."
```

If work runs out, use `next` with a bounded wait. After interruption or a
stale token, run `next` to check saved progress. Each file is replaced
independently. Reconcile any source repair before continuing. For manual
edits, published revisions or recovery of an unsubmitted complete draft,
use `submit --entry "$id"` with the same pair. Add `--partial` only for
unfinished drafts. Revisit later entries affected by a change.

The uploader waits for a submission. This command checks one complete
draft and stages it automatically only when there are no findings.
Run again for the next handoff. Inspect reported issues before accepting.
For a manual check use `validate` without `--accept`.

```bash
"$book" next "${pair[@]}" --role uploader --wait 3m
# Only after resolving the reported issues against the source
"$book" validate "${pair[@]}" --entry "$id" --accept
```

The first two glossary columns hold source and target forms. Separate
parallel pairs with a comma and space, and approved alternatives with
`/`, for example `ancestral tablet / tablet`. Entry validation prints new
findings by default. Acceptance reruns the checks and summarizes an
identical pending report. A change to the text or findings displays
the updated report. Add `--hints` when investigating pronouns or short
quotes rendered as narration. Hints never block approval. Send the readers
only the affected block numbers and unresolved questions.
For Chinese to English, inspect
flags for possible changes in negation, dialogue, named speakers and
numbers, including common written quantities. These checks are heuristic.
Check the full text for fidelity, voice, broken links and omissions.

Acceptance stages `ready.md` for independent review. The translator
can continue drafting in sequence while the same reviewer checks each
entry. Both use the same book, language pair and workspace.

### Compare a draft during translation

Save complete paragraphs to the local draft using an atomic file
replacement. The reviewer can start as soon as the first chunk lands.
Try 100–150 blocks per handoff, fewer for dense passages. For a reviewer
already behind, use larger ranges. The default `next` limit is 125 new
blocks. The second call saves only the prefix the reviewer has read and
returns the next available work across entries or waits for it. Supply the exact
final `Through N` line as `$through`. Keep open questions in scratch.

```bash
"$book" next "${pair[@]}" --role reviewer --wait 3m
"$book" next "${pair[@]}" --role reviewer --entry "$id" --checkpoint "$through" --wait 3m
```

Attach corrections to the checkpoint with repeated
`--finding '18=Restore the missing negation'` arguments. Only inspected
blocks are eligible. Use zero for the heading. After saving a checkpoint,
use the returned entry ID for the next operation. While an earlier entry
awaits changes or validation, the reviewer can read later drafts. Each
handoff prioritizes earlier revisions and offers approvals in order.
Use `--entry` without a checkpoint to inspect only that entry. A checkpoint
on a published revision also stays on the named entry.
Requests survive appends and unrelated edits. Changing the flagged text retires that request and the
reviewer must inspect the revision before approving. Outstanding requests
block approval even after a manual full read.

After a timeout or compaction, repeat the first call. For manual
inspection use `compare --start 1 --limit 125` or `compare --resume`
with the same pair and entry. To save without waiting, use
`compare --checkpoint "$through"`.

`next` retains one displayed prefix per entry in `reader.displayed`.
Confirm only its last `Through N` line. The confirmed wording goes into
`reader.checkpoint`. If the translator edits a block while you read,
`next` saves the wording you saw, reports skipped findings on changed
blocks and shows the edits for inspection. Reissue any still relevant
findings against the revision. Manual `compare --checkpoint` requires
the inspected prefix to match the current draft. After upgrading from
a version without the displayed prefix, rerun `next` before confirming it.

Resume shows changed blocks with their old and new wording, the aligned
source and one neighboring block on each side when available. It also shows
up to `--limit` unread blocks. Changes return immediately even with `--wait`.
Widen the range with `--start` when needed for context. Save a new checkpoint
only after reviewing the changes and all newly shown blocks. Displaying text
does not advance coverage or grant approval.

When the source, pins or title change, the draft shrinks below N, or the
checkpoint is missing or damaged, reconcile against the saved text and
recheck affected passages. If alignment or coverage is uncertain, restart
at block 1. Manual ranges still print the starting prefix for comparison
with the preceding range’s final digest.

### Review the whole pair independently

The reviewer uses the validated result of `next` or `review`, saves the
printed fingerprint and compares every source block, heading and transition
against the staged translation. Match the last `Through N` digest to
the one printed by `review` for the complete text to reuse continuous
coverage. Inspect metadata separately. If coverage is incomplete or
differs, check the missing or changed text before approving. For corrections, send a single list with repeatable
`--finding 'block=correction'` arguments. Use block zero for the title.
The request blocks approval of this version. The translator submits
the revised draft for another pass.

```bash
"$book" review "${pair[@]}" --entry "$id" --request "$fingerprint" --finding '18=Restore the missing negation'
```

Interrupt the next draft early only for consequential errors.
After fixes the uploader repeats validation and the reviewer inspects the
new pair, including all changes since the last complete read. Approve only
the fingerprint the reviewer actually inspected.

```bash
"$book" review "${pair[@]}" --entry "$id"
# After the independent reader has checked the complete pair and all fixes
"$book" review "${pair[@]}" --entry "$id" --approve "$fingerprint"
```

Approval requires a matching checkpoint through the final block. Only
after independently reading the entire validated pair directly may the
reviewer add `--full-read` to attest that read. Both paths check the
fingerprint and outstanding findings. Neither verifies who ran the command.

Changing the staged original, translation or prior pins invalidates the
approval. The CLI verifies the snapshot. The two participants are responsible
for keeping the decisions independent. The translator must never issue
the approval command. After compaction, use the pending entry IDs in
`status` and the scratch notes to resume outstanding reviews.

### Measure local handoffs

```bash
"$book" stats "${pair[@]}" --entry "$first" --limit 20
```

For each new range submitted with `advance`, the report includes its
block numbers, translated body word count, elapsed time and words per
minute. Timing runs from the latest display of the matching range to
receipt of the translated text. It includes lookups, corrections written
alongside the new text and model latency. Only new blocks count toward
words. A correction alone adds no range. Missing timing data cannot
establish a generation rate.

The report also gives UTC receipt times, elapsed intervals and the observed
span for consecutive entries. Preparation can overlap earlier work. File
times reflect the latest saves, including revalidation. They measure
elapsed time, not agent utilization. For token deltas, add one
`--session "role=$path"` per dedicated local Codex JSONL session. Supply
only the sessions for the requested work. The CLI reads cumulative
counters immediately before and within the observed window. Cached input
is included in input. Missing counters or baselines report unavailable.
The window excludes later packaging and may include other work in a
shared session. Keep session logs out of the repository and S3.

### Check and publish a batch

After ten entries or a final partial batch,
recheck the current glossary and repetitions across chapters. Inspect new
findings before acknowledging the batch and publishing.

```bash
bazel run //tools/books/cmd/book -- validate "${pair[@]}" --batch
bazel run //tools/books/cmd/book -- validate "${pair[@]}" --batch --accept
bazel run //tools/books/cmd/book -- status "${pair[@]}" "${reading[@]}"
bazel run //tools/books/cmd/book -- publish "${pair[@]}" --writer "$writer" --limit 10
bazel build "//$pkg:english"
```

Five or more matching blocks from a chapter pair appear as one finding
with block ranges. Publication of a new translation requires a current
batch check with no outstanding findings and an independent approval for
every entry before the first upload. Changes to the glossary, pins
or reviewed text require a fresh batch check. A partial upload can resume
with the same reviewed content.

Only the uploader publishes. Check the writer’s returned path and SHA-256
integrity for each file before atomically updating the manifest for
the entry. After an interruption, rebuild the pinned inputs and
resume. Reconcile a remote success without a recorded pin through the
managed reader before retrying. Use `publish --entry ID` for a reviewed
revision. Previous objects remain available by content hash.

### Verify and export

Every fifty entries and at delivery, build the editions and verify the
language, spine, navigation and rendered chapters against the pinned inputs.
The verifier targets this repository’s single-file-per-entry EPUBs with
Markdown-derived titles. Supply either or both EPUB paths. The optional
package command creates `result/chapters.zip` and `result/<language>.md`
in scratch from published pairs. With `--target-epub` it verifies the
archive against the pinned translation and writes `result/<language>.epub`.
Each output is replaced atomically on repeated exports.

For Corpse Retriever the book package defines confirmed duplicates once
and generates the JSON map from excluded ID to earlier retained ID. Pass
it to both commands so the combined Markdown and EPUBs use the same order.
All pairs remain in the ZIP and publication counts. For unfiltered books
omit the duplicates target and flag. Repeated titles alone do not justify
an exclusion.

```bash
bazel build "//$pkg" "//$pkg:english" "//$pkg:epub" "//$pkg:epub_en" "//$pkg:duplicates"
reading=(--duplicates "bazel-bin/$pkg/duplicates.json")
bazel run //tools/books/cmd/book -- verify "${pair[@]}" "${reading[@]}" \
  --source-epub "bazel-bin/$pkg/epub.epub" \
  --target-epub "bazel-bin/$pkg/epub_en.epub"
bazel run //tools/books/cmd/book -- package "${pair[@]}" "${reading[@]}" --target-epub "bazel-bin/$pkg/epub_en.epub"
```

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
