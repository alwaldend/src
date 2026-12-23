## Context

The recommender components share a Bazel model target and resolve their packaged
inputs through runfiles. The GitLab root uses an explicit Vault state path.

## Decisions

- Group the recommender executable, implementation, model, tests, and diagram
  under `module_0`. Keep their roles visible through the existing `cmd`,
  `internal`, and `test` directories.
- Use `module_2` for the taxi-fare exercise and `out/module_2` for its default
  output directory. Keep upstream dataset paths as provenance.
- Move the GitLab root as a unit. Retain its provider configuration, Terraform
  resource addresses, backend path, credential references, and AppRole.
- Make the course README the index for the module and GitLab runbooks.

## Risks / Trade-offs

The source moves change Bazel labels and model runfiles. Exercise both local
training pipelines and validate the relocated Terraform package offline.
