## 1. Checkout and CI

- [x] 1.1 Add the explicit stable checkout option and exercise two revisions
      with Git history, tags, LFS, and leftover files.
- [x] 1.2 Enable the option on the serial runner, expose a reusable workflow,
      and validate the workflow and OpenSpec change.

## Current behavior at archive

The Forgejo action reuses a cleaned checkout with history and tags. Bucket
assets now load on demand, so the former LFS checkout guarantee is obsolete.
