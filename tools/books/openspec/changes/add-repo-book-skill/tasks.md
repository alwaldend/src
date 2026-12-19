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
