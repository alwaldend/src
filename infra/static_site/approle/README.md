---
title: Static site Vault AppRole
---

The standalone root uses the Vault administrative backend to create
`src_infra_static_site`. Members of `global_admins` can bootstrap the role.
The role uses the standard project KV and Yandex Cloud folder policies.
Its DNS policy allows reading the Cloudflare credential for the global
view. The [DNS roots](../dns/README.md) use separate Vault HTTP state
paths for the parent delegation and the Yandex zone.

For an authorized rollout, apply this root before the
[shared Vault root](../../vault/tf/README.md). The shared root looks up the
entity by name and adds it to `approles`. The Yandex Cloud organization
root then discovers `src-infra-static-site` through that group when it
reconciles folders.
