## Approach

Resolve the case file through Bazel runfiles. When the target selects a profile,
stage the source configuration and write a small reference to its mapping key
in the runner's private temporary directory. Promptfoo resolves the reference
before validating or using the object.
