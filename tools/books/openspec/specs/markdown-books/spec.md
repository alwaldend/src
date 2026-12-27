# markdown-books Specification

## Purpose

Let authors define a Markdown manuscript once in Bazel and export it for ebook
readers.

## Requirements

### Requirement: Chapter targets

Each `book_chapter` MUST order one or more Markdown sections from one
directory in its package. Chapters in an edition MUST use distinct source
directories and MAY share a Bazel package or be reused in other books.

#### Scenario: Shared package

- **WHEN** a single BUILD file declares chapters in two subdirectories
- **THEN** the book accepts both in the specified order

#### Scenario: Conflicting directories

- **WHEN** a chapter mixes directories or two chapters use the same directory
- **THEN** Bazel rejects the invalid target

#### Scenario: Multi-file chapter

- **WHEN** the chapter lists `z.md` before `a.md`
- **THEN** both sections appear in that order in a single EPUB chapter

#### Scenario: Chapter title override

- **WHEN** a book references a chapter with an explicit title
- **THEN** its EPUB table of contents uses that title

#### Scenario: Inferred chapter titles

- **WHEN** a chapter has no explicit title
- **THEN** the manifest and EPUB use the first nonempty YAML front matter
  title in section order, then the first nonempty Markdown H1, then the target name
- **AND** the EPUB omits front matter from the visible body

### Requirement: Ordered book assembly

A book MUST associate a title and publication metadata with a nonempty ordered
sequence of Markdown chapters, independently of the export format.

#### Scenario: Explicit reading order

- **WHEN** an author lists the target for `winter` before the target for `autumn`
- **THEN** the assembled book retains that order for exporters

#### Scenario: Missing chapters

- **WHEN** a book declares no chapters
- **THEN** Bazel rejects the book

#### Scenario: Translated edition

- **WHEN** an author selects translated chapter targets in the same directories
- **THEN** the edition uses only those targets' sources and titles
- **AND** Bazel rejects a chapter with a declared language different from the book's

### Requirement: EPUB export

An EPUB export MUST produce a reproducible EPUB 3 archive with the book's
metadata, rendered chapters, reading order and table of contents.

#### Scenario: Reading a multi-chapter book

- **WHEN** an author builds an EPUB from Markdown chapters
- **THEN** the navigation and spine reference the same chapters in declared order
- **AND** each chapter contains rendered XHTML with its text and formatting

#### Scenario: Rebuilding

- **WHEN** the same inputs are exported twice
- **THEN** both archives contain identical bytes

### Requirement: Resumable translation

The book command MUST use stable source paths in manifest order sorted by
entry ID, retain source titles and provenance, and distinguish reviewed
drafts from published translations. It MUST reject stale inputs and
verify the returned path and digest before recording a publication.

#### Scenario: Duplicate titles

- **WHEN** two entries share a heading and one already has a target pin
- **THEN** preparation selects the other entry without deriving its title from the ID

#### Scenario: Review before publishing

- **WHEN** a translation loses a paragraph or changes after validation
- **THEN** publication stops before sending the changed draft

#### Scenario: Interrupted batch

- **WHEN** an upload fails after the preceding entry was published
- **THEN** the preceding pin remains available and resuming skips that upload

#### Scenario: Reader copies

- **WHEN** the user packages an edition with partially translated entries
- **THEN** the combined Markdown and bilingual ZIP include only published
  pairs verified against their integrity pins

### Requirement: Translation batch safeguards

The book command MUST stage source normalization before draft preparation,
verify published source receipts, report pending findings separately from
manual questions and check EPUB contents against the ordered edition.

#### Scenario: Source publication

- **WHEN** a linked attribution is moved to metadata
- **THEN** a preview leaves pins untouched and the accepted source revision
  supplies the checksum for the subsequent translation checkpoint

#### Scenario: Contextual review

- **WHEN** glossary aliases match but quantities, negation or a speaker change
- **THEN** the validator accepts the aliases and reports the changes for review

#### Scenario: Incorrect EPUB

- **WHEN** an archive omits or changes a pinned chapter or its place in the spine
- **THEN** verification fails for the affected edition

#### Scenario: Continuing after a note

- **WHEN** a recognized author note separates two story chapters
- **THEN** preparation identifies both the note and the preceding story chapter

#### Scenario: Repeated export

- **WHEN** a translated EPUB is supplied for packaging
- **THEN** the verified archive replaces the prior reader copy atomically, including a read-only copy

#### Scenario: Source inspection and replacement

- **WHEN** a batch contains a suspicious original
- **THEN** inspection reports the affected entry before publication, and a reviewed replacement retains both URLs and refuses stale previews

#### Scenario: Reading order

- **WHEN** an editor confirms a duplicate story
- **THEN** reading copies omit the selected duplicate while the archive retains both pinned records

#### Scenario: Current batch review

- **WHEN** a translation batch is missing review or has changed after review
- **THEN** publication stops before the first upload and requires a fresh check

#### Scenario: Independent bilingual approval

- **WHEN** a new or revised entry has passed automated validation alone or either text changed after bilingual approval
- **THEN** publication MUST stop before uploading any part of that entry or batch

#### Scenario: Paired correction

- **WHEN** a published original and translation need a coordinated repair
- **THEN** the book command MUST retain the prior pins until both corrected files have verified receipts

#### Scenario: Archive and reader counts

- **WHEN** a reading order excludes a duplicate
- **THEN** the progress report MUST distinguish archived text from the text in the combined reading copy

#### Scenario: Local source and partial draft

- **WHEN** an uploader stages a corrected original for a new translation
- **THEN** the reviewer can compare available aligned blocks without writing approval state or changing pins
- **AND** changing the source invalidates the pair and requires fresh validation and independent approval before publication

#### Scenario: Waiting for a range

- **WHEN** a reader requests a bounded wait for a draft range
- **THEN** comparison returns up to the requested limit once the starting block is available and prints no draft on timeout or cancellation

#### Scenario: Restaging with the same diagnostics

- **WHEN** the uploader stages different source bytes against unchanged pins and an unchanged draft
- **THEN** earlier acknowledgements do not suppress findings for the new source

#### Scenario: Recover a partial bilingual read

- **WHEN** a reviewer saves the exact inspected prefix and resumes after edits or an interruption
- **THEN** comparison shows English edits with neighboring aligned blocks and the unread range without automatically advancing coverage
- **AND** an incompatible checkpoint requires reconciliation without affecting validation or approval
- **AND** validation always reports new actionable findings, with advisory hints available on request

#### Scenario: Sequential local handoffs

- **WHEN** a translator submits an aligned draft
- **THEN** the uploader can wait for and validate the exact submission without acknowledging unresolved diagnostics
- **AND** the reviewer can checkpoint and fetch work, request block edits and approve only a matching complete read or explicitly attest a full reread
- **AND** the translator can retrieve source, relevant terms, continuity and corrections in order
- **AND** local reporting distinguishes observed stage times and available session token counts from missing measurements

#### Scenario: Asynchronous corrections

- **WHEN** a reviewer saves findings with a checkpoint while the translator continues drafting
- **THEN** a partial submission MUST return outstanding block corrections without waiting or requesting validation
- **AND** appending text MUST preserve those requests until the affected wording changes

### Requirement: Sequential translation chunks

The book command SHALL let a single translator submit new blocks and explicitly
correct earlier drafts in one local operation while the reviewer reads independently.

#### Scenario: Continue a chapter

- **WHEN** a translator supplies the next contiguous blocks for a staged source
- **THEN** the command saves the draft atomically and returns bounded source context, matching glossary entries and open corrections
- **AND** only a complete draft requests validation, without a second submission

#### Scenario: Correct earlier wording

- **WHEN** a translator supplies an edit for an outstanding correction
- **THEN** only the requested block or title may change and completed revisions require fresh validation and review
- **AND** stale edits and duplicate appends cannot overwrite progress

#### Scenario: Concurrent review

- **WHEN** a draft changes after the reviewer reads a range and before the reviewer checkpoints it
- **THEN** the reviewer can reconcile edits against the exact displayed prefix for the same source, title and pins
- **AND** the changed text remains unapproved until independently checked

### Requirement: Independent translation handoffs

The command SHALL keep approvals ordered while exposing unread later ranges, include terminology relevant to each range, summarize previously displayed findings on unchanged acceptance and report local drafting speed separately from elapsed batch time.

#### Scenario: Another draft is readable

- **WHEN** an earlier entry awaits fixes or validation and a later range is readable
- **THEN** the reviewer may checkpoint the later range while earlier approval retains priority
- **AND** a revised earlier range takes priority on the next handoff

#### Scenario: Context and timing

- **WHEN** the translator receives and submits a range
- **THEN** the handoff supplies relevant terminology and the local statistics identify the range, words and observed drafting interval separately from batch duration

#### Scenario: Accepting inspected findings

- **WHEN** validation reruns on acceptance
- **THEN** the command summarizes identical previously reported findings and displays new or changed findings

### Requirement: Coordinated book translation

The book command SHALL support local work by a sequential translator and an independent reviewer without a third worker running routine validation.

#### Scenario: An entry becomes reviewable

- **WHEN** a reviewer has read a complete submitted revision
- **THEN** the reviewer can see the exact pair's metadata, current validation findings and approval identity in one handoff
- **AND** no finding is silently accepted and no publication is possible without explicit approval of the current pair

#### Scenario: The reviewer continues

- **WHEN** a reviewer checkpoints, requests changes or approves a revision in the combined workflow
- **THEN** the command offers the next available work, prioritizing earlier revisions
- **AND** outdated decisions cannot approve changed text or new findings

#### Scenario: The translator resumes

- **WHEN** an earlier chapter needs a correction while the translator has an active range
- **THEN** correction-only calls can preserve the active range without replaying it
- **AND** recovery can retrieve that range, current continuity and relevant advance terminology

#### Scenario: Routine staging and verification

- **WHEN** the operator prepares reviewed originals or checks stored pairs as a group
- **THEN** the command verifies pinned inputs, protects existing work and reports incomplete or changed receipts
- **AND** staging does not publish or grant approval

### Requirement: Review after source repair

The book command SHALL support incremental review of explicitly local source repairs and retain original drafting measurements separately from current review authority.

#### Scenario: An aligned local correction

- **WHEN** an operator identifies a local repair with verifiable coverage and unchanged alignment, headings, metadata and pins
- **THEN** the reviewer can inspect changed source and target blocks with neighbors and continue unread blocks without repeating confirmed unchanged passages
- **AND** fresh validation and independent approval of the exact pair remain mandatory

#### Scenario: Uncertain or wider changes

- **WHEN** changes may affect broader meaning, alignment has changed or confirmation cannot be verified
- **THEN** the workflow supports a full reread without carrying prior approval forward

#### Scenario: Drafting history

- **WHEN** an operator repairs a frozen source after measured drafting
- **THEN** statistics retain the original drafting ranges and durations separately from subsequent work without treating them as review evidence

#### Scenario: An independent check finds a late issue

- **WHEN** a reviewer explicitly reopens an approved but unpublished pair with a matching fingerprint and numbered findings
- **THEN** publication is blocked while the translator corrects that revision and the reviewer inspects the changes and approves again
- **AND** an invalid or stale request leaves the original approval intact

### Requirement: Rolling blind review

For a benchmark the book workflow SHALL make a reproducible blind sample of each current approved pair available during translation, without exposing other readers’ findings or performance data.

#### Scenario: An entry becomes available

- **WHEN** a bilingual reviewer approves a pair in the selected range while later entries are unfinished
- **THEN** the blind reader can obtain its aligned sample immediately, wait for more work and resume without repeating confirmed samples
- **AND** selection is independent of translated wording, with both story endpoints, up to four distinct interior paragraphs and all paragraphs of author notes

#### Scenario: A sampled entry changes

- **WHEN** a pair is withdrawn, changes or loses current approval
- **THEN** the earlier sample cannot confirm the revised pair
- **AND** the initial sample remains inspectable and the new approved pair needs a new check
- **AND** sampling never grants bilingual approval or publication authority

### Requirement: Batch measurement and continuity

The workflow SHALL keep one sequential translator and one independent reviewer in fresh contexts per batch with a bounded continuity handoff and CLI delivery of late corrections.

#### Scenario: A late correction

- **WHEN** the translator has submitted the last draft and the reviewer requests an edit
- **THEN** the translator can receive the edit through the CLI while the benchmark reader finishes
- **AND** first approval and current approval times remain separately observable across reopening and reapproval

#### Scenario: Request accounting

- **WHEN** statistics are requested for a timed window of a local session with request records
- **THEN** each distinct local response is counted once, including context compactions, without counting inherited history or adding cumulative counters
- **AND** cached input, uncached input and output are reported separately
- **AND** legacy cumulative measurements are identified explicitly when request records are unavailable

### Requirement: Blind findings in the review queue

The workflow SHALL deliver a blind reader's numbered objections to the independent reviewer through the local queue for the displayed revision.

#### Scenario: An objection arrives during a wait

- **WHEN** a reader flags an approved sample
- **THEN** a waiting reviewer receives the finding, sampling can progress elsewhere and publication waits for resolution
- **AND** the reviewer can reopen the pair for correction or explicitly resolve the objection without giving the blind reader approval authority

#### Scenario: The approval changes

- **WHEN** the current pair or approval changes
- **THEN** the old objection cannot be applied to the new revision or confirm its sample

### Requirement: Exact translation release

The workflow SHALL preflight the complete requested group before the first writer call.

#### Scenario: A middle entry needs revalidation

- **WHEN** an earlier prefix passes batch validation but the requested range includes an unready entry or a missing required benchmark check
- **THEN** publication fails before uploading anything

#### Scenario: A retry keeps its original bounds

- **WHEN** a writer failure leaves a verified prefix pinned
- **THEN** retrying the same group finishes only the remaining entries without advancing beyond the requested end

### Requirement: Translation delay measurements

The workflow SHALL report measured context compaction time and blind handoff latency independently of drafting time.

#### Scenario: Recorded and unavailable durations

- **WHEN** a selected run contains timed compactions or resolved blind findings
- **THEN** report the observed durations with missing evidence distinguished from measured zero

### Requirement: Efficient translation handoffs

The book command SHALL provide relevant earlier usage and preserve localized author metadata when safely available. It SHALL distinguish risky speaker changes from routine conversational turns, support explicit recovery of inspected work and let bounded workers end after sampling.

#### Scenario: An entry follows a reviewed translation

- **WHEN** a new range contains a phrase with a known prior rendering
- **THEN** the translator receives bounded historical context from trusted earlier pairs
- **AND** an omitted author can inherit a matching localized credit without overwriting an explicit one

#### Scenario: Dialogue changes speaker

- **WHEN** the translation omits routine alternating speaker labels
- **THEN** the reviewer can focus on ambiguous turns and conflicting attributions
- **AND** every paragraph still requires independent reading

#### Scenario: Interrupted reading

- **WHEN** an independent reviewer resumes after seeing a range
- **THEN** the reviewer can identify the last checkpoint and any still-current displayed range
- **AND** display alone never counts as confirmation or approval

#### Scenario: The final sample succeeds

- **WHEN** a bounded translation run has current approvals and independent samples through its end
- **THEN** its waiting workers can finish before publication
- **AND** outstanding feedback or missing or stale approvals cannot signal completion

### Requirement: Translation context and continuity checks

The book workflow SHALL provide source context for blind reading, limit repetitive translation examples and support checking recurring usage across a selected range.

#### Scenario: An approved source contains repairs

- **WHEN** a blind reader checks a sample
- **THEN** the reader can inspect neighboring source text from the same approval without seeing additional translations, findings or metrics
- **AND** the existing sample identity and confirmation requirements are preserved

#### Scenario: A distinctive expression recurs

- **WHEN** earlier usage competes with common conversational phrases
- **THEN** the translator receives bounded examples favoring distinctive terms and avoiding unnecessary repeats

#### Scenario: A recurring term needs correction

- **WHEN** a reader searches for an expression across selected entries
- **THEN** the reader can inspect matching aligned passages and identify each entry and paragraph
- **AND** a search cannot confirm a reading, approve a translation or change a pin

### Requirement: Focused translation review

The workflow SHALL check structural separators, ambiguous dialogue and spelling-dependent clues, prioritize distinctive earlier usage and avoid redundant revision context without reducing coverage.

#### Scenario: An edition loses a transition

- **WHEN** a scene or author separator differs between editions
- **THEN** the source editor assesses its placement in context before translation

#### Scenario: A speaker changes or a name carries a clue

- **WHEN** a third speaker enters an exchange or two spellings sound alike
- **THEN** the reviewer checks that attribution and the timing of the clue survive translation

#### Scenario: Context overlaps

- **WHEN** nearby paragraphs change
- **THEN** the reviewer receives each change and its necessary context without duplicate neighbors in the same display
- **AND** confirmation and independent approval still apply to the exact pair

#### Scenario: A benchmark uses lookup helpers

- **WHEN** a handoff provides historical examples and the translator consults additional sources
- **THEN** the report distinguishes manual lookup calls including helpers, execution time, long response intervals and measured compactions

### Requirement: Traceable source repairs

The translation workflow SHALL retain both edition credits for replacements and surface structural differences and Traditional Chinese spelling risks for explicit inspection.

#### Scenario: Another edition supplies missing text

- **WHEN** a corrected original replaces the source URL
- **THEN** both languages retain the initial URL and the new source through validation and publication

#### Scenario: The editions differ

- **WHEN** an editor compares aligned editions
- **THEN** differences in standalone separators are reported with locations and recorded editorial decisions
- **AND** context-sensitive spelling warnings do not silently rewrite names or ambiguous usages

### Requirement: Measured sequential review

The workflow SHALL provide bounded historical usage and distinguish review effort from elapsed translation and delivery time.

#### Scenario: Recurring terms need context

- **WHEN** the translator needs several missing terms
- **THEN** a bounded lookup can supply relevant earlier renderings together

#### Scenario: Repeated edits and delayed delivery

- **WHEN** one paragraph receives multiple edits and later work continues after approval
- **THEN** the report separates correction requests from distinct edited positions and isolates translation, final review and delivery intervals

### Requirement: Revision coverage and continuity

The workflow SHALL preserve independent blind checks after revisions, make
recurring terms available before final acceptance and distinguish editorial
rework from retries and elapsed time.

#### Scenario: An approved paragraph changes outside the original sample

- **WHEN** a corrected entry returns to blind review
- **THEN** the reader receives the reproducible sample and the changed passages without prior editorial findings
- **AND** the additional passages are distinct from the original benchmark count

#### Scenario: Alternative spellings and early terminology

- **WHEN** a glossary row names multiple source forms with an ambiguous mapping
- **THEN** the workflow identifies the row before it can silently lose coverage
- **AND** provisional mappings can inform the next handoff without changing published content

#### Scenario: Review effort changes during a run

- **WHEN** source repairs, corrections, repeated requests or compactions occur
- **THEN** the workflow preserves available revision evidence and distinguishes retries from new decisions
- **AND** the operator can compare correction rates and slow drafting ranges against the available timing evidence
