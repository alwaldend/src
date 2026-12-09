---
title: MLflow gateway account bootstrap
---

This command uses the operator's Vault OIDC login and MLflow's account API
to reconcile a subject-bound administrator service account. It keeps the
MLflow session in memory and logs out after reconciliation.

The [MLflow infrastructure target](../../../../infra/mlflow/README.md#terraform-gateway-access)
supplies the AL configuration, DNS declaration, and Vault identity metadata
path.
