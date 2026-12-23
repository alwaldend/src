# jdk-tools Specification

## Purpose

Run Keytool through Bazel using the same pinned JDK as Gradle.

## Requirements

### Requirement: Run Keytool from the pinned JDK

The repository SHALL provide a runnable Keytool target with its required
runtime files.

#### Scenario: Run Keytool from Bazel

- **WHEN** a caller invokes the Keytool target
- **THEN** Bazel SHALL run Keytool from the same pinned JDK used by Gradle
