---
title: Tf
description: Terraform config
tags:
  - terraform
---

## Selected userpass entries

[userpass.tf](userpass.tf) contains the explicit user list, initially only
`simeonwarrenbot`. It generates a stable 72-character password for each selected
user and stores the username/password at
`secrets/alwaldend.com/users/<username>/userpass` before updating that login.
Users and the users group receive no storage grant. No deny rules are added.

The existing `simeonwarren` entity receives exact data/metadata read access to
`secrets/alwaldend.com/users/simeonwarrenbot/userpass`. This grants no writes,
namespace listing, or sibling reads. The infrastructure role can manage only
selected userpass entries, including provider-required metadata read/update,
without metadata deletion.

The account's existing alias and token policy settings are preserved. Unchanged
configuration retains the generated password. Vault cannot return userpass
passwords for drift detection; out-of-band changes require managed rotation.
Sensitive state remains in the existing Vault backend. Do not export it or
enable debug logging. KV removal soft-deletes the entry and retains versions.
The [deployment verification](../openspec/changes/archive/2026-12-26-add-simeonwarrenbot-userpass/verification.md)
records the authorized apply and live access checks.

## Public certificate snapshots

This root manages Vault's PKI and SSH issuers. Public snapshots are owned and
refreshed independently by [data/ssl/alwaldend.com/tf](../../../../data/ssl/alwaldend.com/tf/README.md)
and [data/ssh/tf](../../../../data/ssh/tf/README.md); this root does not write them.

The `removed` blocks in `outputs.tf` retire the four former `local_file`
exports with `destroy = false`. A later authorized apply forgets those state
entries without deleting their files. No state migration or Vault operation is
performed merely by moving the checked-in snapshots.

## DNS identities

The [MikroTik AppRole](../../mikrotik/approle/README.md) owns its DNS and
RouterOS credential policies. This root manages the cross-project API writer
group and resolves the MikroTik entity by name for DNS membership.

[Missing DNS-owner AppRoles](approles_dns.tf) compose the existing reusable
AppRole module with an owner-specific DNS policy in `approles/<name>/`.
[DNS access](dns_access/main.tf) grants read-only access to the existing
provider credentials for the owner's views. Existing component identities
receive these policies through their existing module declarations.

[DNS-only group membership](group_dns_approles.tf) adds no policies. These
identities retain their own state and named shared-secret access without
joining the general infrastructure AppRole group or receiving cloud
provisioning, SSH, or PKI permissions.

The operator bootstrap membership follows the existing component pattern.
An authorized Vault apply must create the roles and policies before their DNS
stages can authenticate; source validation does not establish deployed access.
Follow the [DNS migration](../../dns/README.md) for the coordinated cutover and
the [AppRole bootstrap procedure](../../../tools/agents/skills/repo-infra/references/vault.md)
when distinguishing missing deployment from insufficient operator access.

The [Flux](../../flux/approle/README.md) and [Harbor](../../harbor/approle/README.md)
projects own their AppRoles and related policies. Shared Vault resolves their
identities by name for cross-component grants.

## Vast team token delivery

The [Vast.ai AppRole root](../../vastai/approle/README.md) owns the issuer,
its exact-path policies and the [rental group](../../vastai/approle/group_vastai_rentals.tf).
Each direct member is eligible for a full-access alwaldend team key.
Follow the [membership rollout order](../../vastai/approle/README.md#membership-changes)
when adding or removing consumers.

[The ComfyUI role](approle_src_infra_comfyui.tf) owns its own KV and
state subtree. Its operator member can bootstrap the AppRole and browse that
namespace in Vault. List-only permissions on exact metadata ancestors support
UI navigation without access to other secret values. An additional exact-path
metadata read/delete policy lets the component manage and remove all versions
of its web-login entry. Its explicit read permission retains metadata access
when this exact-path policy takes precedence over the namespace wildcard. It does not join the broad infrastructure AppRole group.

The deployment AppRole can also request 24-hour server certificates for
rental IPs through the dedicated `src_infra_comfyui` role on the existing
server intermediate. The policy grants issuance on that exact role and
read access to the mount metadata for Terraform refresh. The rental
receives only its leaf, issuer chain, key and bcrypt login over verified SSH.
The [rental root](../../comfyui/tf_setup/README.md#rent-and-connect)
owns delivery and renewal.

The 2026-12-29 rollout replaced the previous image-generation identity.
The operator's Hugging Face and Civitai credentials now live under the
ComfyUI AppRole. Only the historical Terraform backend remains in the
old namespace.
