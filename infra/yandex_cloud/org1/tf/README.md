---
title: Tf
description: Terraform config
tags:
  - terraform
---

The folder module uses Vault AppRole group members and the standalone
[Images](../../../images/approle/README.md) and
[repository bucket](../../../repo_bucket/README.md) identities.
Both entities must exist before planning. Their folders use the same account
and credential layout as group members without granting the group's PKI
and child token permissions.
