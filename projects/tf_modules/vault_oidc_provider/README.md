---
title: Vault OIDC provider
description: Vault OIDC provider
tags:
  - vault
  - terraform
  - oidc
---

Use `client_read_policy_name` to grant an authentication role read access
to this client's ID and secret. The output contains only the policy name.
The [Flux Operator role](../../../infra/flux/approle/operator_oidc.tf)
binds it to a single Kubernetes service account.
