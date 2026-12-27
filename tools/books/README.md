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

![The book CLI connects the source editor, translator, bilingual reviewer, optional blind reader and S3.](assets/translation.svg)

Start a fresh session for one sequential translator and another for one
independent bilingual reviewer at each batch boundary. Keep both active
throughout that batch, including revisions and recovery after compaction.
Both use local files. The translator owns prose, glossary
and continuity. The reviewer prepares terminology ahead of drafting and
checks the translation as it arrives. The CLI handles staging, validation,
recovery and publication. Use a source editor when originals need repair.
Keep the writer with the operator responsible for delivery.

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

Each role can invoke the built `"$book"` directly from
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
`prepare` below. Publish both files together after bilingual review. For a separate source-only cleanup, use the owning upload target.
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
the previous translation. When a second edition supplies missing text,
use that entry's public URL as `source` in the corrected Markdown. Keep the
initial URL as `original_source`. Preparation carries both credits into
the fresh translation draft. Validation fills missing credits and rejects
conflicting ones. Check both headers, then follow the validation
and bilingual review steps below with the same `--entry` and `--work`.
Use `publish --entry "$id" --writer "$writer"` for this revision. The
manifest changes only once both files have verified pins. If interrupted,
check the manifest before resuming the same pair.

### Freeze each local source

For damaged originals, compare each affected chapter in full against a
second readable edition. Resolve isolated recognition errors in context
and preserve genuine variants. For each comparison, save the extracted
paragraphs in ignored batch scratch with the entry ID, public URL and
digest. Keep the alignment to the original preview, including gaps,
joins and splits. In each comparison directory save the following files.

- `text.txt` has one nonempty UTF-8 paragraph per line.
- `metadata.json` contains the public comparison `url`, plus `sha256` for
  the exact text file and `preview_sha256` for the verified Markdown.
  Use the normalization preview under `$work/originals/$id/` if the
  original needed changes, otherwise the pinned bytes. Use lowercase
  hexadecimal digests.
- `alignment.tsv` has two columns without a header. Cover both texts in
  order using one-based inclusive ranges such as `4`, `5-7` or `-` for a gap.
  The preview comes first, then the comparison.

Run the first command to list differences. Record each decision in a
headerless TSV. Copy the first four columns of the report (entry ID,
both ranges and the comparison fingerprint), then append the editor's
reason as the fifth column. The second command rejects missing, duplicate
or stale rows for this entry. Recheck decisions if the text or alignment
changes.

```bash
comparison=(--entry "$id" --input "$comparisons/$id")
"$book" separators "${pair[@]}" "${comparison[@]}"
"$book" separators "${pair[@]}" "${comparison[@]}" --decisions "$decisions"
```

Compare punctuation-only blocks separately at their aligned positions.
Two dialogue lines may belong to different scenes. Check the surrounding
action before restoring a divider or removing an interruption.
Keep repair locations and any extra sources with the handoff so another
reader can check a disputed line even after the editor exits. Keep
comparison files local. In Traditional Chinese, inspect spelling prompts
from `scan` and `prepare` in context. For example, locative 這裡 and the
distance term 里程 use different characters. Never replace every 里.

Keep three to five verified entries ahead
of the translator, replenishing the buffer as drafts arrive. Stay within
the requested range. Set `first` to the stable starting ID and `count` to
the number of entries, including any intervening notes. For example,

```bash
work="out/translation/$pkg/zh-Hant-en"
group=$(( count < 5 ? count : 5 ))
"$book" prepare "${pair[@]}" --stage --entry "$first" --limit "$group"
"$book" preview "${pair[@]}" --context --entry "$first" --limit "$group"
```

Limit each group to verified originals. Set `group` lower if fewer are
ready. For manual corrections add `--input "$corrections"` to the group command.
Store overrides as `$corrections/<entry>/<from>.md`. For other entries
the command checks the generated previews against current originals and
uses the pinned bytes where no normalization is needed. It checks the
whole range before releasing new entries. Rerunning reuses identical
handoffs and rejects conflicts with existing work.

Give each reader the command path, book and language arguments, shared
workspace, entry bounds and open questions. Omit prior transcripts and
build logs. The translator gets continuity through `next`. The reviewer
uses `preview --context` once at startup for voice, arc, recent notes,
open questions, the first source-bound brief, preceding endings and glossary
matches for the opening 125 paragraphs. This leaves drafting time untouched.
Run later previews without `--context`.

`preview` lists up to ten recurring Han phrases per entry with first
block numbers. It excludes glossary matches and phrases from up to five
available previous sources. Check candidates against the full passages.
Within each group of up to five entries it also lists up to ten phrases
seen in multiple entries, including names used only once in each.
The first entry and block locate the original context.

The bilingual reviewer can keep provisional decisions in
`$work/provisional/<first-unpublished-ID>.md`, for example
`$work/provisional/0037.md`. Use the same Markdown table as the glossary.
Update it atomically so concurrent readers see complete rows. Only
matching rows appear in staged previews and translator ranges. The
versioned glossary still governs validation. Starting a new batch after
publication leaves the old advice behind. Reconcile confirmed rows into
the book glossary at delivery and recheck all affected entries.

The reviewer can record names, relationships, puns or open questions
in a local brief before the translator starts. Bind the advice to the
current source by prefixing the exact frozen receipt and a blank line.

```bash
{ cat "$work/$id/frozen"; printf '\n\n'; cat; } > "$work/$id/brief.md" <<'BRIEF'
At block 38 the speaker is the younger brother. Keep his nickname in dialogue.
BRIEF
```

Keep voice and recurring terms in the book’s versioned `glossary.md`.
Keep the current plot and relationships in `$work/arc.md`. Entry starts
and recovery show up to 1,024 characters each of the opening prose
paragraph of the glossary, the arc and the matching brief. A changed
source invalidates the brief.

For a single unchanged entry or an explicit repair, use one of

```bash
"$book" prepare "${pair[@]}" --entry "$id"
"$book" prepare "${pair[@]}" --entry "$id" --input "$corrected_markdown"
```

Check the staged source against the original before handing it off.
`status` lists prepared IDs separately from validated drafts. Keep the
reference frozen. If a repair is necessary, pause that entry and notify
both readers. Use the second command for a full reread. If preparation
is interrupted, repeat the same command with the same input. During a
full reread, inspect `previous[].unresolved` in `$work/$id/corrections`
and reissue findings that still apply against the new paragraphs.
If a correction is strictly local and preserves paragraph alignment, use

```bash
"$book" prepare "${pair[@]}" --entry "$id" --input "$corrected_markdown" --local-repair
```

Resolve outstanding requests first. The operator must check the scope
of the edit. Use a full reread for moved passages, changes to identities
or relationships, or uncertainty about context. The command checks the
old coverage and falls back to a full read when it cannot verify reuse.
Reconcile the draft, refresh any brief and resubmit. The reviewer checks
the old and new readings, target edits, surrounding passages and unread
text with `review --next` before checkpointing again. A changed reference
always requires fresh validation and explicit independent approval.
Publish the corrected source with the translation after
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
For Chinese sources, the translator can also see up to two examples of
unlisted phrases from the last 24 entries. Examples use aligned paragraphs
from verified pins or current local approvals. Check them against the
glossary and the current scene. The ranking favors complete names of works
in Chinese title marks (2–16 Han characters), recurring bilingual names
and speaker labels supported by an English name outside the dialogue.
One example can cover multiple speakers. Bundle remaining names and
aliases in one bounded [concordance search](#check-a-recurring-decision).
Ordinary advances avoid repeating
recent examples. Starting again with
`next` can restore context after interruption.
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
H1 or YAML title and optional author on the first chunk only. On omission,
`advance` looks for the most recent localized credit for the same source
author in the last 24 entries. Supply the author explicitly for a new credit or
a different rendering. Verify both headers when reviewing. Validation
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
complete revision for validation, then returns open corrections
and the next available range. Use the new token each time. Keep translating
while the reviewer reads. Include explicit corrections with the next chunk
using repeated `--fix "$fix=replacement"` arguments. Set `$fix` to the
value following `Fix: ` for that request. It identifies the entry, block
and reviewed wording, so edits elsewhere do not invalidate it. Block zero
is the title. Each replacement is a single line. To apply only corrections,
omit `--at` and stdin. If the active range is unchanged, reuse the
returned token and the text already displayed. Run `next` to redisplay it.

```bash
"$book" advance "${pair[@]}" --fix "$fix=Little Yuan leaped ashore."
```

After submitting the last draft, keep calling `next --role translator
--wait 3m` for late corrections. Use `advance --fix` as they arrive. Continue
through final review, including the blind check when enabled. Agent messages
alone cannot wake a translator for a correction saved by the CLI.
After interruption or a
stale token, run `next` to check saved progress. Each file is replaced
independently. Reconcile any source repair before continuing. For manual
edits, published revisions or recovery of an unsubmitted complete draft,
use `submit --entry "$id"` with the same pair. Add `--partial` only for
unfinished drafts. Revisit later entries affected by a change.

### Check drafts while the translator works

The independent reviewer can start as soon as the first chunk lands.
Use one command per handoff. After reading all displayed text, pass the
exact final `Through N` line as `$through`. Include corrections with
repeated `--finding '18=Restore the missing negation'` arguments. Use
zero for the title. Send meaning and continuity problems promptly. Bundle
style edits into the same checkpoint and avoid a second pass for equivalent
word choices. Confirm only the last displayed prefix.

```bash
"$book" review "${pair[@]}" --next --wait 3m
"$book" review "${pair[@]}" --next --entry "$id" --checkpoint "$through" --wait 3m
```

Each call returns the next available task or waits up to the timeout.
Follow the returned ID. Read ahead during earlier corrections. Recheck
changed blocks with neighboring text, skipped findings and all unread
blocks. The queue prioritizes earlier revisions. A checkpoint records the
exact displayed wording, even if the draft changed while you read.
Changing a flagged block retires that request. Reissue it if needed.
A stale or damaged checkpoint can require rereading from the start.
Resume after a timeout with the first command. Saved work persists.

Coordinated checkpoints acknowledge the entry and block number. The
returned `Through` line identifies the next range to confirm.
After an interruption, `review --next --recover` can offer the exact
`Through` line and block numbers from an unconfirmed display, including
previously displayed target edits if the revised prefix still matches.
Source repairs and changed edit context require rereading. Use that
checkpoint only when you have already read the entire range and still
have its findings. Otherwise run `review --next` without `--recover` to
see the text again. A changed range needs a fresh read. Edits before the
range remain visible when you submit the recovered checkpoint.

On a complete, submitted and fully inspected draft, the command runs
validation and shows both sets of metadata, any findings with their
aligned text, the final digest and a `Decision` token. Review them before
using that token. A mismatch requires inspecting the current report.

The first two glossary columns hold source and target forms. Separate
parallel pairs with a comma and space, and approved alternatives with
`/`, for example `ancestral tablet / tablet`. Repeat the target for each
source alias or put them on separate rows. A single source can have an
English title containing commas. Ambiguous lists report the table and
line at preview, drafting or validation. Entry validation prints new
findings by default. Acceptance reruns the checks and summarizes an
identical pending report. A change to the text or findings displays
the updated report. Add `--hints` when investigating pronouns or short
quotes rendered as narration. Hints never block approval. Send the readers
only the affected block numbers and unresolved questions.
For Chinese to English, inspect
flags for possible changes in negation, dialogue, named speakers and
numbers, including common written quantities. These checks are heuristic.
Once a two-person exchange is established, straightforward alternating
turns can continue without an explicit name on each English line. Check
speaker changes and interruptions closely. A bare reply after three
distinct consecutive speaker labels gets a specific warning, even for
names missing from the glossary. Check whose line it is in context.
Adjacent surnames written differently but translated with the same
quote-final name can also prompt a warning. Keep clues available when
readers first see them, even if the characters can only hear the name.
Use `--hints` to investigate routine turns.
Check the full text for fidelity, voice, broken links and omissions.

### Decide on the complete pair

The reviewer compares every paragraph, heading and transition, including
all corrections in context. Approve only the exact inspected pair in
order. Use one of the following commands with the displayed decision.
Both return the next available task. Keep waiting until the last review
and any benchmark checks finish. Resume with `review --next --wait 3m`
after a timeout, without repeating a saved decision.

```bash
"$book" review "${pair[@]}" --next --entry "$id" --request "$decision" \
  --finding '18=Restore the missing negation' --wait 3m
"$book" review "${pair[@]}" --next --entry "$id" --approve "$decision" --wait 3m
```

An explicit approval acknowledges that exact report, stages `ready.md`
and records bilingual approval. Changes to the staged original, translation,
prior pins or current diagnostics invalidate the decision. A request
blocks approval until corrected and rechecked. The CLI verifies the
snapshot and coverage. It cannot verify the reader’s identity. The
translator must never issue an approval.

If another check finds an error after approval and before publication,
the reviewer can reopen that exact pair. Use the current `Fingerprint`
from the first command in the second. For a queued blind finding use
the [objection token](#check-a-rolling-blind-sample) instead.

```bash
"$book" review "${pair[@]}" --entry "$id"
"$book" review "${pair[@]}" --entry "$id" --reopen --request "$fingerprint" \
  --finding '18=Restore the missing negation'
```

This withdraws approval and queues the correction for the translator.
You can inspect and reopen an approved pair with new batch findings
without accepting them. Pending findings still block approval and publication.
Publication, reopening and source restaging take an exclusive lock on the
book directory. If the lock is busy, check the pins after the other command
finishes before retrying.
Use `advance --fix` and `review --next` as usual, then repeat the batch
check before publishing. Use the published revision workflow for entries
already in the manifest.

### Manual recovery and published revisions

For a single entry use `compare --entry "$id" --start 1 --limit 125`
or `compare --resume` and save a matching prefix with
`compare --entry "$id" --checkpoint "$through"`. If coverage is uncertain,
reread from block one. For manual staging use `validate --entry "$id"`,
then add `--accept` after inspecting any findings. The separate
`next --role uploader` and `next --role reviewer` commands remain available
for split validation and reading. Keep the same pair and workspace.

Use `review --entry "$id"` to get the staged pair’s fingerprint. The
independent reviewer can request corrections with `--request "$fingerprint"`
and numbered findings, or approve after full coverage with
`--approve "$fingerprint"`. Only after independently reading the entire
validated pair directly may the reviewer add `--full-read` to attest that
read. Outstanding requests still block approval. Revalidate and recheck
each revised pair.

For a narrow spelling or attribution repair, an independent reader can
reuse a verified review of the published pair. After validating the new
pair in a fresh workspace, run the following comparison.

```bash
"$book" compare "${pair[@]}" --entry "$id" --work "$revision" --prior-work "$published_work"
```

Check all four headers, each changed passage with its neighbors, and
the current validation findings. The command verifies the old approval
against both pins and requires unchanged translated prose, titles,
authors, entry kinds and paragraph alignment. If the change affects the
story elsewhere or prior evidence is insufficient, read the whole pair.
Otherwise save the displayed `Through` line using `compare --checkpoint`
and approve the new fingerprint with `review` in the revision workspace.
The comparison itself records neither coverage nor approval. Revalidate
individual entries if the glossary changes their findings or an older
draft lacks edition credits. Updated Markdown needs fresh approval.
Published revision checkpoints include the translation's author credit.
Reread if an older checkpoint cannot establish that credit.

### Check a recurring decision

Record a character's aliases, pronouns and any viewpoint exceptions in
the glossary. When a decision changes, search the translated portion
of the batch, including the entries already approved. For example,
to check a character referred to both by name and by description, run

```bash
bazel run //tools/books/cmd/book -- concordance "${pair[@]}" \
  --entry "$first" --limit "$translated" --term 元寶 --term 狼狗 --term Yuanbao
```

Set `translated` to the number of consecutive entries to inspect.
Each `--term` is a case-insensitive literal alternative in either language.
The search covers body paragraphs. It reads pinned text or the current
shared draft and labels partial coverage. Share pending edits before
searching. An entry without a translation cannot be searched. The command
shows matching paragraphs with neighbors, so check the surrounding
pronouns as well as direct mentions. Search more general aliases in a
smaller range if needed. Distinguish other characters and dialogue from
narration. Inspect earlier published uses before changing an established
rendering.

A search does not validate or approve text. Use the normal review queue
to correct drafts, reopen affected approvals and recheck changed pairs.
Use the published revision workflow for changes to published entries.

### Check a rolling blind sample

For a benchmark, start a separate reader while translation is underway.
Set `first` and `count` to the entire requested range including notes.
For a new batch starting at the first unpublished entry, pass the same
`--through-entry "$last"` to every translator `next`, `advance` and
`review --next` invocation, including corrections and decisions. Set
`last` to the final entry ID. Continue after `No work` and let both
workers finish when the current approvals and samples cover that range.
Omit this option for a workflow without blind sampling. The worker
boundary does not select or authorize a publication.
Give the reader only the sample, relevant glossary entries and the source
context needed to interpret it. The CLI shows neighboring source paragraphs
from the same approval without disclosing their translations. If more is
needed, use `$work/<entry>/source.md` for that revision. The original under
`bazel-bin` may still lack repairs. Keep earlier decisions and metrics private.

```bash
samples=("${pair[@]}" --entry "$first" --limit "$count")
"$book" sample "${samples[@]}" --wait 3m
"$book" sample "${samples[@]}" --checked "$token" --wait 3m
```

The first command waits for an approved pair. Compare both headings and
all displayed paragraphs before passing the value after `Sample:` as
`token` in the second command. Each confirmation returns the next available
sample or waits. Resume with the first command after a timeout. The command
checks the whole range each time, so earlier revisions take priority.

The story sample includes the first and last paragraphs and four distinct
interior paragraphs, or the complete text for short entries and author
notes. The book path and stable entry ID seed the selection. Only the
original structure affects the positions. Each retained excerpt stays
in `$work/<entry>/samples/` for comparison. Source neighbors are display
context only and do not increase the count of sampled pairs.
On a new approval the same benchmark appears with every changed source
or target pair in reading order. An overlapping pair appears once. The
footer separates additional pairs from the benchmark. The CLI keeps
unconfirmed additions across interruptions and requests the whole entry
when earlier coverage or alignment cannot be compared. Check all displayed
pairs, including additions, before confirming. Use the token from the
latest display. Recovering a larger selection invalidates the old token.

For a problem in an unpublished sample, replace the confirmation with a
finding for a displayed block. Use zero for a heading and repeat
`--finding` as needed in the same call. For edits to a published pair use
the manual revision workflow.

```bash
"$book" sample "${samples[@]}" --flag "$token" --finding '18=Check the negation' --wait 3m
```

The blind reader can check other entries immediately. The CLI keeps
the report with this approval and wakes the bilingual reviewer's
`review --next --wait 3m`. The reviewer inspects the flagged blocks with
their neighbors and uses the returned `Objection` token for one decision.
Use the first command for a correction or the second for a false alarm.

```bash
"$book" review "${pair[@]}" --entry "$id" --reopen --request "$objection" \
  --finding '18=Restore the missing negation'
"$book" review "${pair[@]}" --entry "$id" --dismiss "$objection"
```

Return to `review --next`. Pending objections appear in `status` and block
publication. A dismissal preserves the translation and returns the sample
to the blind reader for explicit confirmation. Escalate disagreements that
remain after a dismissal. A correction requires fresh bilingual approval
and a new sample. Repeat `sample` without
`--checked` or `--wait` before benchmark delivery. Require `Samples checked:
N/N` over the selected range. A timeout or `No work` leaves entries pending.
Blind checks cannot approve text or upload files.

### Measure local handoffs

```bash
"$book" stats "${pair[@]}" --entry "$first" --limit "$count"
```

For each new range submitted with `advance`, the report includes its
block numbers, translated body word count, elapsed time and words per
minute. Timing runs from the latest display of the matching range to
receipt of the translated text. It includes lookups, corrections written
alongside the new text and model latency. Only new blocks count toward
words. A correction alone adds no range. Missing timing data cannot
establish a generation rate. Explicit source repairs preserve earlier
measurements as `superseded drafting` revisions. Count each delivered
word once when reporting throughput, even when a passage was redrafted.

Compare `first.submission`, `first.approval` and `bilingual.review` to
separate the first review from later corrections. The first approval
receipt survives reopening. Older workspaces may lack this time. The
latest approval must still match the pair. `Final review wait` runs from
the last initial submission to the latest approval across **all** selected
entries. It is unavailable until every entry has both receipts.
File times measure elapsed handoffs. They cannot establish utilization.

`Translation to last initial submission` starts with the latest display
of the accepted opening range. `Approval to selected end` needs current
approvals and an explicit time window containing the final approval.
Call it delivery time only when the end marks verified exports.

`correction_requests` counts distinct numbered findings including follow-ups.
Resending the same wording for the same block on one source revision
increments `correction_retries`. Redisplaying the queue changes neither
counter. Rephrased findings count separately.
`requested_positions` counts distinct entry and paragraph pairs.
`edited_positions` counts positions changed since the first request
within any recorded revision. A source repair preserves earlier counts
and edit outcomes. A position number can refer to different text after
realignment. Titles have separate counters. Check `entries_with_history`,
per-entry revision counts and timing coverage before reporting totals.
Missing evidence stays unavailable.

For tokens, add one `--session "role=$path"` per dedicated local Codex
JSONL file. The command counts unique local `token_usage_record` responses
by their timestamps, including compactions, and skips inherited history.
Cached input is included in input. `source=legacy-cumulative` identifies
older logs that require a baseline before the window and can omit
compaction costs. A missing measurement is reported as unavailable.
The default window excludes later packaging. For a full run, record the
UTC time before source preparation and after verified delivery. Supply
both RFC 3339 timestamps to report the selected span and measure token
deltas across that window, including coordination. For example,

```bash
"$book" stats "${pair[@]}" --entry "$first" --limit "$count" \
  --start-time "$started" --end-time "$delivered" \
  --session "coordinator=$operator" --session "translator=$translator" \
  --session "reviewer=$reviewer" --session "source=$editor" --session "sample=$reader"
```

`blind_to_reviewer` measures each recorded objection from filing to
reopening or dismissal. Pending reports have no measured delay yet.
`compaction_elapsed` sums timed local context compactions wholly inside
the selected window. `timed_compactions` reports coverage over distinct
local completion events in that window. Completion events and metered
requests can differ. Missing endpoints never count as zero elapsed time.
These intervals can overlap drafting and each other.

For sequential Codex sessions, `executions` counts completed `exec` calls
inside the window. `lookup_calls` counts each such call once when its
command receipts show `rg`, `grep`, `awk` or `concordance --term`, including
commands inside helpers. This is a heuristic. Other search tools can be
missed and an awk command can do other work. `command_coverage` reports
the number of completed executions with command evidence. With none,
lookup counts are unavailable. `lookup_elapsed` includes other operations in
the same call and excludes planning and reading the results.
With command evidence, `wait_calls` and `wait_call_elapsed` separate calls
containing waits from other calls. A wait can share a call with a lookup.
These elapsed times include any other work in the same execution.

`long_tokens_per_second` divides `long_output` by `long_elapsed` across
timed calls with at least 1,200 output tokens. The interval runs from
the previous tool return to dispatch, less measured compaction time.
The usage receipt must follow dispatch within one second. Planning,
latency and corrections can contribute to these intervals. Use this
estimate to compare similar drafting workloads. It cannot measure a
provider's decoding speed or establish how much time a change will save.

Match `slow_response` and `compaction_window` times to drafting ranges.
The five slowest measured large responses per role include cached and
uncached input, overlapping compaction time and the previous execution
duration when available. Compare correction requests by entry against
the reviewer's category counts. For each ten numbered chapters include
intervening notes and divide each count by English body words in that
interval, then multiply by 10,000. Report partial intervals separately.
Inspect representative passages before attributing a rate change to the
translator, the reviewer or a loss of context.

Identify mixed sessions and missing counters. Keep session logs out of
the repository and S3. Report the translator-to-approval interval
separately. Overlapping review time belongs to the same elapsed interval.

### Check and publish a batch

Every ten entries and at the end of the requested range,
recheck the current glossary and repetitions across chapters. Inspect new
findings before acknowledging the batch and publishing. For a benchmark,
finish the [rolling blind check](#check-a-rolling-blind-sample)
and resolve any errors through the same review path.
Keep the original `first` and `count` including author notes throughout
delivery. Use `--require-samples` for a benchmark. Omit that flag for
an ordinary release without a blind reader.

```bash
bazel run //tools/books/cmd/book -- validate "${pair[@]}" --batch
bazel run //tools/books/cmd/book -- validate "${pair[@]}" --batch --accept
bazel run //tools/books/cmd/book -- status "${pair[@]}" "${reading[@]}"
bazel run //tools/books/cmd/book -- publish "${pair[@]}" --writer "$writer" \
  --entry "$first" --limit "$count" --require-samples
bazel build "//$pkg" "//$pkg:english"
bazel run //tools/books/cmd/book -- readback "${pair[@]}" --entry "$first" --limit "$count"
```

Five or more matching blocks from a chapter pair appear as one finding
with block ranges. An intermediate batch check may stop at the first gap.
For publication, `--entry` is required and `--limit` is the exact number
of consecutive entries, defaulting to one. The CLI checks the entire
range before the first upload. New translations must start at the first
unpublished entry and have current batch validation, independent approval
and no outstanding findings. Changes to the glossary, pins or reviewed
text require a fresh batch check. Retry an interrupted release with the
same bounds and flags. The CLI verifies and skips a matching pinned prefix
without extending the range.

The CLI verifies writer receipts before updating the entry’s manifest
pins. `readback` checks both rebuilt files against their pins, the exact
local pair and its preparation, validation and bilingual receipts. Keep
those receipts until readback succeeds. After an interruption, rebuild the pinned inputs and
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
