# review-delivery Specification

## Purpose

Make validated pull-request review delivery reliable and concise while preserving exact-candidate and mutation consistency checks.

## Requirements

### Requirement: Guarded reply and resolution

The CLI SHALL offer a single review-address operation using a preparation receipt for the published candidate, a thread ID, and a reasoned reply file. It SHALL derive current expectations, post at most one reply per durable reply receipt, and resolve only the verified resulting thread. A retry SHALL resume an existing valid reply receipt rather than posting another reply.

#### Scenario: Address a finding

- **WHEN** the published head and unresolved thread match the supplied candidate receipt
- **THEN** the operation posts the reasoned reply, verifies it, resolves the unchanged thread, and returns the resulting inventory

#### Scenario: Candidate or thread changes

- **WHEN** the published head differs or the target thread changes during processing
- **THEN** the operation refuses mutation or stops further mutation with diagnostic state

### Requirement: Pre-mutation read recovery

The CLI SHALL preserve the original unexpired reply receipt when a transient provider read or advancing review epoch prevents observing a coherent inventory before any resolution mutation. It SHALL retain single-use consumption on attempted mutations, semantic mismatches, and expiry, without extending authority.

#### Scenario: Advancing epoch before resolution

- **WHEN** read-only inventory collection observes an advancing GitHub epoch before resolution
- **THEN** the operation reports that resolution was not attempted and leaves the original unexpired receipt available for a guarded retry

#### Scenario: Unknown mutation result

- **WHEN** a resolution mutation was attempted but its result cannot be verified
- **THEN** the receipt remains consumed and the tool requires fresh inspection

### Requirement: Bounded complete inventory

Review inspection SHALL include every returned thread and comment while fetching the first comment page with the thread page. It SHALL fetch additional comment pages when necessary and retain request, byte, and node limits, identity checks, and duplicate detection.

#### Scenario: Many ordinary threads

- **WHEN** every returned thread has one page of comments
- **THEN** inspection obtains their comments without one separate details request per thread

#### Scenario: Comment pagination

- **WHEN** a thread has more comments than its embedded page
- **THEN** inspection follows its cursor and returns all comments or refuses incomplete state

### Requirement: Delivery consumes Codex reviews without initiating them

The delivery procedure SHALL NOT request a Codex review or post a Codex mention
to initiate a review after publication, including after a review-driven rewrite.
It SHALL continue inspecting remote feedback, handling findings with guarded
operations, and reporting review outcomes for the published candidate. Codex
review configuration SHALL remain outside the delivery skill.

#### Scenario: Initial publication

- **WHEN** delivery creates a pull request
- **THEN** it inspects available remote feedback without requesting a Codex
  review, posting a Codex mention to initiate review, or configuring Codex reviews

#### Scenario: Review-driven update

- **WHEN** delivery publishes a correction in response to review feedback
- **THEN** it inspects feedback for the new head without requesting another
  Codex review or posting a Codex mention to initiate one
- **AND** it preserves guarded replies, thread resolution, and honest reporting
  when review completion cannot be observed

### Requirement: Local review before each pull-request publication

The delivery procedure SHALL require a local code review using the
`review-agent` workflow before each pull-request creation or update. The review
SHALL cover the complete merge-base-to-prepared-candidate diff, including
documentation and configuration changes. The caller SHALL evaluate all findings,
fix in-scope defects, and review the corrected candidate before publication.
Passing checks or a remote review SHALL NOT substitute for local review.

#### Scenario: First publication

- **WHEN** a prepared candidate has passed its required checks
- **THEN** the caller completes local review before creating its pull request

#### Scenario: Candidate changes during delivery

- **WHEN** a review fix, rebase, or other edit changes the reviewed candidate diff
- **THEN** the caller reviews the updated candidate before publishing it

#### Scenario: The PR superseded an intermediate approach

- **WHEN** the diff contains unused code or configuration added earlier in the PR
- **THEN** local review removes it before publication
- **AND** any compatibility required by deployed state or existing consumers is retained with its dependency recorded

### Requirement: Simplification review for each delivery

Each local delivery review, including any independent review, SHALL check the
complete candidate for hardcoded settings and unnecessary complexity. Reviewers
SHALL trace values that vary across supported uses to their authoritative source
and look for simpler ways to meet the requirements. The caller SHALL correct
in-scope defects, preserve required behavior and compatibility, and record the
outcome of both checks in the existing review evidence.

#### Scenario: A candidate duplicates existing functionality

- **WHEN** an existing tool can satisfy the same requirements
- **THEN** the reviewer checks whether the candidate can reuse it
- **AND** the delivery evidence records the disposition

#### Scenario: A default masks an ignored setting

- **WHEN** a caller always uses the default even though its configuration accepts other values
- **THEN** the reviewer identifies a supported value that exposes the problem and traces the caller to the setting
- **AND** the reviewer preserves constants required by the protocol

### Requirement: Remote feedback handling after each publication

The delivery procedure SHALL require remote feedback inspection after each
pull-request publication. The caller SHALL fix valid in-scope feedback, locally
review and validate the resulting candidate, publish it, and reply with the
reasoned change before resolving its thread. Inapplicable feedback SHALL receive
a reasoned reply before resolution. Reviews running for the final head SHALL be
observed through a supported mechanism; unavailable results or unsupported
resolution SHALL be reported as incomplete rather than successful.

#### Scenario: Remote finding requires a fix

- **WHEN** remote feedback identifies a valid in-scope defect
- **THEN** the caller corrects, checks, locally reviews, and publishes the new
  candidate before replying and resolving the finding with guarded operations
- **AND** the caller inspects feedback again for the updated publication

#### Scenario: Review cannot be verified

- **WHEN** the available provider cannot observe review completion or resolve
  a feedback thread
- **THEN** the caller reports the remaining review state and capability limit
  without claiming full review completion

### Requirement: Resolve agent ergonomics findings before final preparation

For substantial work or recurring friction, the delivery caller SHALL complete
an agent ergonomics review before final candidate preparation on each supported
forge. The caller SHALL correct actionable in-scope findings and include those
corrections in the candidate. The caller SHALL record each actionable deferred
finding in maintained OpenSpec, with evidence, the responsible component, the
next action, and a verification criterion.

#### Scenario: Review finds an in-scope correction and a deferred improvement

- **WHEN** an ergonomics review identifies an in-scope correction and an improvement outside the current task
- **THEN** the caller includes the correction in the candidate and records the deferred improvement in maintained OpenSpec
- **AND** the caller still performs the regular local review of the final candidate

#### Scenario: Review has no actionable findings

- **WHEN** an ergonomics review finds no actionable issue
- **THEN** delivery proceeds without creating a separate ergonomics artifact
