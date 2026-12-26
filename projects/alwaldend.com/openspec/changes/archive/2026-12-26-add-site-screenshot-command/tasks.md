## 1. Screenshot command

- [x] 1.1 Write the offline command fixture before implementation and verify real
      full-page PNG output, configuration, asset loading, and failure handling.
- [x] 1.2 Implement and expose the Bazel screenshot command; run it on the actual
      built site and inspect the three requested screenshots and their manifest.
- [x] 1.3 Document the supported invocation and options in the owning README;
      verify the command's help matches that contract.

## 2. Verification

- [x] 2.1 Run configured formatting, command tests, strict change validation,
      mandatory repository quality and semantic lint against the prepared candidate.

Git and the AL receipt own publication state for the updated pull request.

## Archive review

The screenshot command captures local assets and always removes the temporary
profile. command_test covers invalid requests, themes and output files.
