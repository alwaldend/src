## Local lifecycle verification

Terraform 1.14.8 used the Bazel-built provider with the repository's MLflow
3.18.0 runtime, a disposable SQLite database, and fixture API keys. All three
resources were created, updated in place, and destroyed. The gateway listed
the new endpoint, an endpoint import converged, and three subsequent plans
reported no changes. MLflow reported the rotated credential's masked suffix.
The state and its backup contained neither fixture key.

Gateway inference and the deployed OIDC and mutual TLS path require separate
verification against their configured environments.
