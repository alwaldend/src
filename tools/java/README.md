---
title: Java tools
description: Repository-pinned JDK and Java command-line tools
---

Use `//tools/java:runtime` for the pinned JDK and `//tools/java:keytool` for
certificate and keystore operations. The keytool target carries the JDK files
it needs at runtime.

```sh
bazel run //tools/java:keytool -- -help
```
