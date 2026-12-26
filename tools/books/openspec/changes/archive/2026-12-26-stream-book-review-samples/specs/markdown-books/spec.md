## ADDED Requirements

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
