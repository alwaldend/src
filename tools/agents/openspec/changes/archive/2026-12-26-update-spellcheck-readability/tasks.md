## 1. Spellcheck output

- [x] 1.1 Cover the default response with and without a readability fix in
      the behavioral eval cases. Validate the eval configuration with the offline
      Bazel target.
- [x] 1.2 Update the skill's response instructions and verify both branches
      against the specification and the Bazel skill validator.

## 2. Substantive review

- [x] 2.1 Stage a case with contradictory and insufficient evidence in the
      new skill's offline eval configuration.
- [x] 2.2 Add the composed skill and verify that Bazel stages it with both
      referenced skills and generates its discovery link.
