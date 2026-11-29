## Why

The self-hosted F-Droid repository accepts release APKs built by Bazel. This
app can remove its parallel Gradle build until it needs official F-Droid
submission.

## What Changes

- Remove the app-local Gradle configuration and generated dependency files.
