# Helm evaluation coverage

The cases distinguish new deployments, which use Kustomize with vendored
manifests, from maintenance of existing Helm releases and libraries.

The offline check validates the skill and Promptfoo configuration.
Live evaluation is omitted because the evaluation subject cannot inspect
Bazel runfiles or render packaged charts. The project's render test
exercises the packaged library separately.
