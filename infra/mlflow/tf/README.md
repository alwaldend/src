---
title: MLflow gateway Terraform
---

This root manages gateway endpoints on the MLflow tracking server. It owns
independent state in Vault. Its normal Terraform commands select the AL
token injector, which uses the existing MLflow AppRole to mint an OIDC token.

Complete the [gateway account setup](../README.md#terraform-gateway-access)
first. Set `MLFLOW_TRACKING_CLIENT_CERT_PATH` to a client certificate and key
PEM when connecting through shared ingress.

Declare the complete desired set of endpoints in [gateways.json](gateways.json).
The inventory declares `openai-astra`, `openai-sol`, `openai-terra`, and
`openrouter`. The three OpenAI endpoints share one connection. The
OpenRouter endpoint uses the DeepSeek Flash Latest alias.

Store one `api_key` field per provider in the `secrets` KV v2 mount under
`alwaldend.com/vault1/approles/src_infra_mlflow/gateway_credentials/openai`
and `alwaldend.com/vault1/approles/src_infra_mlflow/gateway_credentials/openrouter`.
AL reads each key and its KV version together. It passes the keys to
Terraform as ephemeral inputs and uses the KV versions to detect rotation.
Write a new version of the relevant Vault entry and apply to rotate a key.

The current inventory sets `enable_endpoints` to `false` while VPN egress is
pending. Terraform creates the connections and model definitions. Set
`enable_endpoints` to `true` once VPN egress is ready to provision callable
endpoints with usage tracking enabled by default. Disabling endpoint
provisioning or removing an endpoint from the inventory plans its deletion.

```sh
bazel run //infra/mlflow/tf:tf.plan
```

The corresponding `tf.apply` command uses the same inputs and starts with
a fresh token.
