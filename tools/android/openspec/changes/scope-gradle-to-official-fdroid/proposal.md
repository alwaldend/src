## Why

Android guidance required a second build even for apps distributed as
Bazel-built APKs through Alwaldend's own F-Droid repository.

## What Changes

Require a parallel Gradle project only for official F-Droid submissions.
Keep existing app builds and release tooling unchanged.
