## Decisions

Use Bazel's `http_archive` with an explicit ZIP type and the publisher's
checksum. The existing `:collection` alias exposes a filegroup of the
extracted PNG and JSON files under their upstream filenames.
