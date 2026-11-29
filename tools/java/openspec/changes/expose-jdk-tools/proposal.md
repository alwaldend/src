## Why

F-Droid needs a reproducible Keytool executable and Gradle consumes the same
pinned Java runtime.

## What Changes

- Provide a shared Java runtime and runnable Keytool target.

## Capabilities

### New Capabilities

- `jdk-tools`: Use command-line tools from the pinned Java runtime.
