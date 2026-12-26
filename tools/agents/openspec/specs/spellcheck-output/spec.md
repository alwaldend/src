# spellcheck-output Specification

## Purpose

Give readers a copyable proofread version and practical feedback about how
the prose reads. Provide a companion workflow for assessing the accuracy and
quality of its content.

## Requirements

### Requirement: Default proofreading response

For proofreading and readability requests, the skill SHALL return the full
proofread text in a fenced Markdown block, followed by a brief readability
review. If the review identifies a material improvement, the skill SHALL
return a complete revision in a second fenced Markdown block. Explicit
output instructions SHALL take precedence.

#### Scenario: Proofread prose can read more clearly

- **WHEN** a proofreading or readability request uses the default format
  and the proofread text has a material readability issue
- **THEN** the first block preserves the original phrasing apart from
  objective corrections, the review explains the issue, and the second block
  addresses it while preserving the original meaning

#### Scenario: Proofread prose already reads well

- **WHEN** the proofread text is clear and natural for its audience and purpose
- **THEN** the review says it reads well and the response ends there

#### Scenario: The caller requests corrected text only

- **WHEN** the caller requests only the corrected text without a code fence
- **THEN** the response consists of the corrected text in that format

### Requirement: Substantive review after proofreading

The `spellcheck-and-review` skill SHALL apply the spellcheck workflow and
then assess the text's material factual claims, reasoning, and missing
context. It SHALL cite the evidence supporting its findings, identify claims
that could not be verified, and preserve the author's claims in the editing
pass unless the user requests substantive changes.

#### Scenario: Evidence contradicts a factual claim

- **WHEN** an authoritative source contradicts a material claim
- **THEN** the editing pass preserves the claim and the content review
  explains the discrepancy with a citation and a supported correction

#### Scenario: Available evidence is insufficient

- **WHEN** the reviewer cannot verify a material claim from the available sources
- **THEN** the content review identifies the uncertainty and the evidence
  needed to resolve it
