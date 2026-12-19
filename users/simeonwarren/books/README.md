---
title: Books
description: Books and book data
tags:
  - books
---

## Books

{{< alwaldend/docs_misc_books >}}

## Corpse Retriever Markdown

With repository bucket access, run
`bazel build //users/simeonwarren/books/corpse_retriever`.
The original Traditional Chinese files appear under
`bazel-bin/users/simeonwarren/books/corpse_retriever/<entry>/zh-Hant.md`.
Read directories in numeric order to include author notes and repeated
chapter titles. Each chapter can hold additional languages and assets.
Build `//users/simeonwarren/books/corpse_retriever:epub` for the EPUB.

## Book data

{{< readfile file="books.toml" code="true" >}}

## Author data

{{< readfile file="authors.toml" code="true" >}}
