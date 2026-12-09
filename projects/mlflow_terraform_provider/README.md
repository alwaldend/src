---
title: MLflow Terraform provider
description: Terraform management of self-hosted MLflow AI Gateway endpoints
statuses:
  - active
languages:
  - go
tags:
  - terraform
---

This provider manages basic AI Gateway resources on a self-hosted MLflow
tracking server using the MLflow 3.18 management API. Its source address is
`registry.terraform.io/alwaldend/mlflow`.

| Resource                    | Purpose                                                                                       |
| --------------------------- | --------------------------------------------------------------------------------------------- |
| `mlflow_gateway_connection` | Creates a connection for an LLM provider with a single API key and rotates that key in place. |
| `mlflow_gateway_model`      | Registers a provider model using a connection ID.                                             |
| `mlflow_gateway_endpoint`   | Exposes one primary model under a named gateway endpoint.                                     |

The resource supports one primary model with full traffic weight. The gateway
can be queried through the OpenAI-compatible API using the endpoint name
as the model. Configure the tracking server, permissions, budgets, and
multi-model routing separately as needed.

Set `usage_tracking = true` to record gateway requests as traces in an
MLflow experiment. Traces can include model inputs and outputs. MLflow
creates the experiment when enabling usage tracking. The example enables
it explicitly. Omission disables tracking on new endpoints and preserves
the server setting on existing endpoints.

## Build and configure

```sh
bazel build //projects/mlflow_terraform_provider
```

The provider is available from the repository build. To use the binary
locally with Terraform 1.11 or newer, point a private Terraform CLI
configuration at the directory containing `terraform-provider-mlflow`:

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/alwaldend/mlflow" = "/absolute/path/to/provider/directory"
  }
  direct {}
}
```

Set `TF_CLI_CONFIG_FILE` to the file. With this override, run Terraform
`validate`, `plan`, and `apply` directly for the [gateway example](examples/gateway/main.tf).
Bazel Terraform consumers can select `//projects/mlflow_terraform_provider:provider`
for Linux x86-64.

Set `MLFLOW_TRACKING_URI` or the provider's `tracking_uri` to the tracking
server URL. Supply `MLFLOW_TRACKING_TOKEN` for bearer authentication or
`MLFLOW_TRACKING_USERNAME` and `MLFLOW_TRACKING_PASSWORD` for Basic
authentication. For mutual TLS, `MLFLOW_TRACKING_CLIENT_CERT_PATH` points to a
combined certificate and private-key PEM. To add private trust roots, set
`MLFLOW_TRACKING_SERVER_CERT_PATH`. HTTPS is required for remote servers.
The provider identity needs permission to manage the resources it owns.

Inject the upstream API key from Vault or your secret manager through an
ephemeral sensitive variable, as shown in the example. Terraform uses the
write-only `api_key_wo` field and retains only `api_key_revision`. Increment
that revision while supplying the new key to rotate it. MLflow encrypts and
stores the key in its backend. Configure the server's
`MLFLOW_CRYPTO_KEK_PASSPHRASE` before creating connections.

Each resource accepts its MLflow ID for import. After importing a connection,
set a revision and supply its key to establish Terraform-managed rotation.
A connection name or provider change requires replacement. Endpoint refresh
detects a mismatched primary model or extra model mappings, and apply restores
the configured single-model mapping. If a create response is lost, check the
server for an existing object and import it before retrying.
