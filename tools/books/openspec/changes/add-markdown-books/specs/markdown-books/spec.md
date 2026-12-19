## Purpose

Let authors define a Markdown manuscript once in Bazel and export it for ebook
readers.

## ADDED Requirements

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
