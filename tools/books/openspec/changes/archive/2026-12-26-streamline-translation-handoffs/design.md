## Context

The translator writes sequentially while the reviewer reads and the uploader
validates complete drafts. The three roles share local files. A separate
submit, feedback lookup and source read for every chunk waste turns.

## Goals / Non-Goals

Return useful work on each translator turn and preserve exact review coverage.
Keep storage, publication, chapter order and independent approval unchanged.

## Decisions

- Add one local advance operation for appending Markdown and applying explicit
  numbered corrections. Check the expected start, source and draft before
  writing. Reuse the same submission checks for edited entries. Keep manual
  submit for existing clients.
- Bound source output to the next range, matching glossary rows and continuity.
  Return open findings with the affected bilingual text. Avoid replaying an
  entire draft to recover a few paragraphs.
- Retain the last range shown to the reviewer in local scratch. If an edit
  races a checkpoint, acknowledge only an exact previously displayed prefix
  and show the differences for fresh inspection. Keep mismatched source,
  title, pins and unknown checkpoints invalid.

## Risks / Trade-offs

A correction may arrive while another entry is being drafted. Bind it to the
reviewed wording, preserve unresolved requests and require revalidation.
Each entry uses atomic file replacement. A retry must preserve saved work.
