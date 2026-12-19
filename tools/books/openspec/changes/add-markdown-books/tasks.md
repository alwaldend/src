## 1. Chapter and book rules

- [x] 1.1 Add a two-chapter Bazel test and observe it fail before implementation.
- [x] 1.2 Implement `book_chapter` and `book`, then check the assembled manifest for chapter order and titles.
- [x] 1.3 Exercise two language editions and verify that Bazel rejects a mismatched chapter.

## 2. EPUB export

- [x] 2.1 Build `book_epub` and test the archive structure, Markdown rendering, links and reproducibility.
- [x] 2.2 Document the API and verify the example and OpenSpec workspace with Bazel.

## Verification

- The first Bazel fixture failed to load the absent rules. The exporter tests
  initially failed to compile without the writer.
- `bazel test //tools/books/...` passes the edition, directory, archive,
  rendering and OpenSpec checks. The two independent English exports have
  identical bytes. Inspection confirmed the French manifest uses only French
  sections and the English link to autumn resolves inside the EPUB.
- `bazel build //tools:docs` includes the new documentation.
