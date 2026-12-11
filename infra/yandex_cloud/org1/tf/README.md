---
title: Tf
description: Terraform config
tags:
  - terraform
---

The folder module uses Vault AppRole group members and the standalone
[Images identity](../../../images/approle/README.md). The Images entity
must exist before planning. Its folder uses the same account and credential
layout as group members without granting it the group’s PKI permissions.
