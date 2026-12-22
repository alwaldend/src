---
title: Llama.cpp Vault AppRole
---

This root declares `src_infra_llama` and grants bootstrap access to the
existing Vault administrators. The AppRole can update endpoint metadata when
Terraform publishes the address and delete web login and endpoint metadata
when the rental is released. Members of `global_admins` inherit read
access to the web login and its version metadata through a dedicated reader
group. This root uses the shared Vault administrative backend.

The dedicated server role permits IP SANs and limits certificate validity to
one day. The deployment AppRole can request certificates through that role.
Terraform refreshes the certificate using read-only access to the configured
server PKI mount metadata. Web login readers receive no mount access.
Vault validates IP syntax but cannot check rental ownership. Treat this
AppRole as trusted to issue for arbitrary IPs. The rental and web readers
receive no issuance permission. The rental root selects the observed IP
and excludes the placeholder common name from SANs.

Review and apply this root before reconciling shared AppRole membership in
[the Vault root](../../vault/tf/README.md). Then follow the [rental setup instructions](../tf_setup/README.md) to provision
the dedicated Vast.ai team key.
