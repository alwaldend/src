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
