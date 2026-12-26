## 1. Chapter and book rules

- [x] 1.1 Add a two-chapter Bazel test and observe it fail before implementation.
- [x] 1.2 Implement `book_chapter` and `book`, then check the assembled manifest for chapter order and titles.
- [x] 1.3 Exercise two language editions and verify that Bazel rejects a mismatched chapter.

## 2. EPUB export

- [x] 2.1 Build `book_epub` and test the archive structure, Markdown rendering, links and reproducibility.
- [x] 2.2 Document the API and verify the example and OpenSpec workspace with Bazel.

## 3. Shared chapter packages

- [x] 3.1 Accept distinct chapter directories within one Bazel package.
- [x] 3.2 Reject mixed section directories and repeated chapter directories.

## Chapter titles

- [x] Resolve chapter titles in the manifest and omit YAML metadata from rendered Markdown.

## Book command

- [x] Run manifest resolution and EPUB export as sibling book subcommands.

## Verification

- The first Bazel fixture failed to load the absent rules. The exporter tests
  initially failed to compile without the writer.
- `bazel test //tools/books/...` passes the edition, directory, archive,
  rendering and OpenSpec checks. The two independent English exports have
  identical bytes. Inspection confirmed the French manifest uses only French
  sections and the English link to autumn resolves inside the EPUB.
- `bazel build //tools:docs` includes the new documentation.
- The shared-package test initially failed analysis and the split-directory
  fixture was incorrectly accepted. Both now pass alongside the original
  package and translation tests. The 812-entry EPUB was byte-identical
  before and after consolidating the chapter packages.
- Before title resolution the manifest used target names for both YAML and
  H1 test cases. The updated tests cover precedence, inline formatting,
  invalid metadata, generated sources and omission of YAML from XHTML.
- The old positional exporter rejected the explicit EPUB subcommand. Both
  actions now use the book command and reproduce the original 812-entry
  manifest and EPUB byte for byte.

## Sequential translation

- [x] Prepare source entries and report resumable progress from integrity pins.
- [x] Validate alignment and flag translation risks for review.
- [x] Verify and checkpoint batch uploads and test interrupted recovery.

## Translation checks

The CLI reproduced the combined reader copy and twenty bilingual Markdown
files from the first ten published translations. Entry 0011 was next.
A local 51-entry simulation failed at upload 14, resumed after 13 verified
pins, triggered the review reminder at 50 and exported 102 files.
No production upload was needed for these checks.

## Batch reliability

- [x] Normalize and publish originals before taking draft checkpoints.
- [x] Separate pending review findings from questions and support terminology variants.
- [x] Check polarity, quantities, dialogue, speakers and repeated passages.
- [x] Verify rendered editions against the ordered pins and test interruption recovery.

Verified the 812-entry original and twenty-entry English EPUB against the
pinned Markdown. In a separate local replay of entries 11–20 the revised
checker raised 12 terminology findings, down from 51. After individual
review, the batch surfaced two repeated lines. Rechecking an unchanged
accepted batch left no pending findings. A fixture writer exercised
normalization, a failed upload at entry 14, retry and delivery of 51 pairs.

## Continuing editions

- [x] Preserve narrative context across author notes and distinguish negative idioms.
- [x] Repackage verified English EPUBs atomically alongside Markdown.

Replaying entries 21–30 reduced negation warnings from twelve to three.
The regression tests still flag five reversed meanings. A second export
replaced a read-only 30-entry EPUB with the verified bytes.

## Source and batch review

- [x] Scan originals before publication, support reviewed replacements and retire stale previews.
- [x] Group overlaps, match verb forms and bind publication to batch review.
- [x] Apply reviewed duplicates and repeated heading cleanup to reading outputs only.

## Independent review and corrections

- [x] Require separate approval of every bilingual pair and protect paired revisions.
- [x] Flag OCR fragments, disambiguate glossary matches, honor note metadata and separate reader counts.

The original publication test sent the first entry before the second had
approval. The regression test now verifies zero writes until both are
approved. A failed second receipt preserves both previous pins. Replaying
entries 56, 59 and 60 removed three spurious glossary findings and retained
the other five warnings. Preparing entry 66 points back to the note
at 65 and the story at 64.

## Local translation pipeline

- [x] Stage corrected originals before first translation and preserve paired publication across retries.
- [x] Support incremental comparison and verify stale sources, partial drafts and full approvals.

Replayed entry 0071 in four 100-block ranges with the build inputs
disconnected after preparation. Every prefix matched through validation.
The staged English file matched the published bytes. Tests cover a
changed prefix, corrected notes and resuming a partial paired batch.

## Local draft handoff

- [x] Bind findings to staged source bytes and exercise restaging with identical diagnostics.
- [x] Let readers wait for a draft range locally with a deadline and cancellation.
- [x] Remove the isolated TWKAN notice in entries 122–130 and preserve quoted uses.
- [x] Recognize single-word names with internal punctuation and retain word boundaries.

An isolated replay of entry 111 returned 175 blocks immediately, waited
for block 176 and matched the previous prefix when the next 175 arrived.
It created no approval. Restaging the same numerical warning against a
changed source now requires fresh acknowledgement. Entry 114 retained
three negation warnings and cleared all six false Min’an warnings.

## Resume a bilingual read

- [x] Keep an explicit local checkpoint for inspected text and show revisions with context and unread blocks.
- [x] Keep blocking findings visible and make optional language hints available on demand.
- [x] Verify append, edit, stale checkpoint, cancellation and approval boundaries.

In an isolated replay of entry 122, the reviewer saved 180 blocks.
An edit at block 18 and 20 appended blocks produced blocks 17–19 and
181–200. The final digest matched all 648 validated blocks without
creating an approval. Both diagnostic modes showed the same 20 findings.
The default omitted 17 hints.

## Coordinate sequential work

- [x] Replace manual handoffs with ordered role commands and test recovery, reviewer decisions and reporting.

In an isolated 648-block replay, wait resumed with the changed block,
its neighbors and 20 appended blocks. Validation held all 20 findings
for review. The final checkpoint matched without creating approval.

- [x] Deliver corrections between chunks while translation and review continue independently.

## Archive review

The books rules and EPUB and translation tests cover input rejection, stale
checkpoints and chunk feedback. The record documents a resumed 51-pair run.
