# Kustomize evaluation coverage

The cases exercise Bazel updates and freshness checks across multiple
files, transitive remote references, per-component Bazel packages,
shared bases, the Flux bootstrap and sync roots, Flux source
filters and the choice between External Secrets and Terraform bootstrap.
The offline target checks the packaged skill and Promptfoo configuration.

The shared read-only Promptfoo runner cannot inspect the source artifact,
run Bazel updaters or verify Vault and controller readiness. A live model
evaluation would leave those checks untested, so this suite stays offline.
