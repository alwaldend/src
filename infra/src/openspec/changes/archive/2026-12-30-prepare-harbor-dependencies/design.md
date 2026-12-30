## Decisions

Use the existing pinned download directly. Give the file its Helm archive name and expose the chart through the package's existing Bazel label. Keep the existing publisher as a file consumer.

## Risks

Renaming a download can break callers that assume a filename. Inspect the publisher's runfiles and verify the checksum and chart metadata before delivery.
