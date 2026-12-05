## Forgejo baseline

[Run 191](https://forgejo.alwaldend.com/alwaldend/src/actions/runs/191) at
`9868d3312fb92d1e645b5ef9fbd88e921c56f90e` finished with passing build and
lint phases, three failing tests, and one skipped test. The complete job log
ended with the checkout post-step and the runner's failure status.

| Diagnostic                                  | Cause                                                                                                                                                        |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Git initial branch warning                  | The checkout action initializes a repository without an explicit initial branch.                                                                             |
| Gazelle drift and Go deprecation diagnostic | Three packages drifted from generated declarations. A missing import mapping made Gazelle invoke the deprecated Go module-discovery fallback for the fourth. |
| TruffleHog history test                     | Seven unmatched findings at immutable source locations.                                                                                                      |
| TruffleHog tracked-checkout test            | Five unmatched findings in the checked-out files.                                                                                                            |

The scanner completed both scans with verification disabled. Bazel displayed
the wrapper's finding exit code, 183, as Signal 55. The reviewed matches are a
public Hugging Face model revision, a GitLab group namespace in a course URL,
and Terraform data source labels. The historical entries in the scanner
policy record the detector, file, line, commit, and reason.

## Local verification

The repaired Gazelle test passed. The history scan completed with 21 findings
approved and zero unmatched. The checkout scan completed with one finding
approved and zero unmatched. A command fixture verified the file digest
approval after an unrelated commit and confirmed that modified content,
different coordinates, malformed policy, and a history scan cannot use it.
A local Git initialization with the workflow environment selected `master`
without a warning. Affected semantic lint passed.

The shared Bazel cache volume was full. Validation used an ignored task-local
output base and writable downloader cache with existing cached inputs.
