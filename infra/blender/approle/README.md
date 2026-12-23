---
title: Blender Vault AppRole
---

This root creates `src_infra_blender` with bootstrap access for `global_admins`.
It uses the Vault administrative backend. Rental state lives separately
under the component AppRole.

For an authorized rollout, review and apply this root first. Apply the
[Vast.ai AppRole root](../../vastai/approle/README.md#membership-changes)
to reconcile the rental group and key delivery permissions. Apply the
[Vast.ai team root](../../vastai/alwaldend/README.md) last to store the
dedicated full-access team key at
`secrets/alwaldend.com/vault1/approles/src_infra_blender/vastai`.
