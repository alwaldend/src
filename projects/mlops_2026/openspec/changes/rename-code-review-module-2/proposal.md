## Why

Use the course module numbers for the recommender and taxi-fare exercise and place
the GitLab Terraform root directly under the MLOps project.

## What Changes

- Move the recommender executable, implementation, model build, tests, and diagram to `module_0`.
- Rename the taxi-fare exercise to `module_2`, including its default output directory.
- Move the GitLab Terraform root to `gitlab` and update its documentation and Bazel callers.
- **BREAKING** Update the affected Bazel labels and Python import paths to the new locations.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The existing capability requirements cover the same application, training,
and Terraform behavior at the new paths.

## Impact

The project index, module documentation, Bazel build graph, runfiles, and GitLab
runbooks reference the new paths. The existing Terraform state and resource
addresses are reused.
