## Context

The Terraform provider already reads `MLFLOW_TRACKING_TOKEN`. Vault can issue OIDC ID tokens to an authenticated entity, and the pinned MLflow authentication plugin can bind a non-interactive provider to an external service account.

## Decisions

Use the existing MLflow AppRole with a gateway signing key, audience, and one-hour identity token. Terraform publishes the audience, account name, and AppRole entity ID as metadata in the deployment AppRole's existing Vault namespace. The tracking deployment trusts this issuer independently of the Vast.ai coordinator. A separate bootstrap command under `tools/vault/cmd` uses the operator’s existing Vault login and MLflow’s OIDC and JSON API endpoints. It reconciles a subject-bound administrator account and refuses conflicting existing identities.

The gateway Terraform root selects the AL Vault injector and owns an independent state. The checked-in gateway inventory owns endpoint declarations, and AL injects provider keys as ephemeral inputs. Each key’s Vault KV version supplies its Terraform rotation revision. The injector mints once per Terraform process and leaves TLS settings to the caller.

## Risks

Vault provisioning must precede the tracking deployment. Account reconciliation requires an existing MLflow administrator. Terraform operations must finish within the token lifetime.
