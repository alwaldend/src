## 1. Book workflow

- [x] 1.1 Cover import, translation and missing writer scenarios in evaluations.
- [x] 1.2 Package and register the workflow and verify discovery and examples.
- [x] 1.3 Cover interrupted web imports, duplicate titles and completeness checks.
- [x] 1.4 Exercise language selection and shared chapter directories.

## Chapter titles

- [x] Prefer chapter title front matter and explain the fallback order.

## Verification

The evaluation target was missing before implementation. Skill validation
and all ten books, discovery and Buildifier tests passed. The example EPUB
navigation lists Ice & Snow then Autumn in en-GB and Hiver then Automne in
fr. Offline checks did not upload files or grade model responses.

The updated Promptfoo cases passed offline configuration validation. The
shared evaluation does not exercise browser verification or grade live imports.

## Web serial cleanup

- [x] Require ad removal in both raw and translated chapters and validate the evaluation case.

## Translation glossary

- [x] Keep shared terminology in source control alongside the book, outside S3 and the EPUB.

## Translation continuity

- [x] Document a single translator, compaction recovery, review cadence and batching.

## Translator responsibilities

- [x] Give the persistent translator ownership of routine work, progress every five entries, and documented Bazel run commands.

- [x] Reuse the default workspace, retain narrative context and limit routine handoffs to five-entry checkpoints.

- [x] Document source inspection, replacements, reading exclusions and publication gates.
- [x] Require one persistent reviewer to compare each complete pair and recheck fixes. Exercise the handoff in skill evaluations.

The translator investigated the validation diagnostics for seven revised
pairs. The same independent reviewer reread the fixes and recorded a
separate approval for each final pair before publication.

## Overlapping sequential work

- [x] Separate the persistent uploader, translator and reviewer. Exercise local handoff and recovery in evaluations.

The offline evaluation configuration and skill staging tests pass.
Measure elapsed time and source restaging on the next live batch.

- [x] Exercise local handoff, uploader validation and consolidated review feedback.

Entries 111–115 used local draft and revision markers. The uploader
validated each revision and the independent reviewer checked all 1,671
aligned blocks and approved the final pairs.

## Reviewer handoff

- [x] Diagram the overlapping roles and publication gate in the skill.
- [x] Exercise checkpoint recovery, focused corrections and independent approval in the skill evaluations.

- [x] Render the packaged Mermaid reference for the book documentation
      and check both themes from a frozen source to verified readback.

## Coordinate sequential work

- [x] Replace manual handoffs with ordered role commands and test recovery, reviewer decisions and reporting.

- [x] Deliver corrections between chunks while translation and review continue independently.

- [x] Show the translation and review loop and the approval required for publication in one flowchart.

- [x] Show chapter extraction, the three agents and the S3 bucket in the workflow.

- [x] Label each relationship with the action the agent performs.
