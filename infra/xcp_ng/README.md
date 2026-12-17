---
title: XCP-ng
date: 2026-09-05
description: Xen Orchestra resource sets, VM templates, and XCP-ng hosts
tags:
  - terraform
  - xcp-ng
---

Terraform in `tf` manages a Xen Orchestra resource set for every
entity in Vault's `approles` group, following `infra/pve/tf`. Resource sets
are the XO grouping and delegation mechanism; XCP-ng host pools represent
physical clusters and are not created per AppRole.

`resource_set_inventory` assigns a pool, template, network and optional
additional storage repository by name. Native provider lookups resolve their IDs
and reject ambiguous matches. Each AppRole also receives its own storage
repository. Subjects are the exact synchronized OIDC users
selected by Vault issuer and immutable AppRole entity UUID. Bootstrap has
synchronized the 18 AppRole users; new AppRoles need their first OIDC login
before Terraform can bind their sets. `resource_set_cpu_limit` defaults to
32 CPUs per set. Creating a set does not allocate CPUs or reserve disk capacity.

The development resource set additionally receives the dedicated `Runner cache`
SMB storage repository. The existing host has the SMB3 driver and client. The
[shared NAS root](../nas/truenas/README.md) owns AppRole accounts and mandatory
transport encryption. The [development NAS project](../nas/approles/src_infra_dev/README.md)
owns its namespace, cache and shares in separate state. The XCP-ng AppRole reads
its own account at `shared/read/approle/src_infra_xcp_ng/nas` for this connection.
The cache UNC path is `//nas.alwaldend.com/src_infra_dev_runner_cache`.
Named NAS ACLs grant parent traversal and cache modification; namespace share
ACLs prevent connection to the development namespace share. Jobs and guest
configuration receive no SMB credential; XAPI retains its mount credential.

The pinned provider lacks an SR resource. `module.runner_cache` therefore
invokes the existing XO helper's `ensure-cache-storage` command once under the
Terraform backend lock. It creates absent storage, verifies its type, pool and
ownership marker, and preserves a matching repository on an explicit rerun.
It rejects ambiguous or conflicting inventory and never deletes or reformats an
existing repository. After a failed creation response, inspect the inventory
before retrying: server-side creation may already have completed.

This is creation-only bootstrap: ordinary plans do not refresh its PBD settings,
credential rotation is coordinated separately, and forgetting its Terraform
record leaves the repository intact. Host/share changes require explicit
reconciliation. Do not run the helper concurrently outside the owning workflow.
Before deployment, apply Vault groups/grants, the shared NAS root, and
`//infra/nas/approles/src_infra_dev:tf.apply` for the namespace and runner share,
before this root.
The complete runner VM apply and guest mount follow in `infra/dev`. This source change does not deploy any of them.

## AppRole VM disk storage

The shared XCP-ng pool has a dedicated SMB storage repository for each
canonical Vault AppRole. The repository name matches its
[NAS export](../nas/xcp_ng_vm_storage/README.md). XO includes the repository in
the AppRole's resource set and grants Admin on that repository to its exact
synchronized OIDC user. This permits standalone VHD import with the AppRole's
XO session. Resource-set VM creation and disk attachment still require the
corresponding VM permissions. Template conversion requires pool administration.
The website's resource set uses the Generic Linux BIOS base template.

Apply the NAS VM storage stage before `//infra/xcp_ng/tf:tf.apply`. First OIDC
login can occur before or after provisioning. If the XO user is absent during
provisioning, the next apply after login binds its permissions.

The creation-only SMB helper verifies a repository's pool, driver, and
ownership marker before reusing it. The Terraform lookup checks the same
properties before assigning the repository to an AppRole. A conflicting
repository fails the lookup. The helper does not reconcile mounts or remove
storage when an AppRole leaves the group. Retire backing storage through an
explicit retention decision.

## Xen Orchestra configuration

The provider is pinned to `vatesfr/xenorchestra` 0.41.0. The single
`infra/xcp_ng/BUILD.bazel` configuration supplies administrator authentication for
XCP-ng infrastructure operations: its named `xcp_ng` Vault AppRole injects
`XOA_TOKEN` from key `xoa_token` in
`secrets/alwaldend.com/vault1/approles/src_infra_xcp_ng/xoa`.
Forgejo instead uses its own Vault identity through the
[XO login plugin](cmd/xo_login/README.md), which issues an invocation-scoped
XO session and revokes it on shutdown. It retains its own Terraform backend
and does not inherit the infrastructure administrator token. Token values
are not Terraform inputs or outputs.

The default endpoint is `wss://xoa.xcp-ng.alwaldend.com`. DNS maps the XO
appliance to `192.168.1.206` and the XCP-ng host to `192.168.1.213`.
TLS verification is enabled. `xoa_insecure` is an explicit temporary
bootstrap override for an appliance whose certificate has not been replaced.
The HTTP backend stores state under the AppRole's `tf_backend` Vault path.

## OIDC and certificates

`infra/vault/tf` owns the `src_infra_xcp_ng_provider` OIDC client, the
`src_infra_xcp_ng_users` and `src_infra_xcp_ng_admins` groups, and the
`src_infra_xcp_ng_pki_server` ACME role. Apply those scoped prerequisites
before the XO configuration. The callback is
`https://xoa.xcp-ng.alwaldend.com/signin/oidc/callback`.

XO must have the `auth-oidc` plugin installed and trust Vault's CA. The
Terraform provider has no plugin resource, so `module.oidc` invokes
the packaged Go JSON-RPC helper directly, without a shell. It configures
Vault discovery, the client, and the `user groups` scopes, enables autoload,
and verifies the plugin is loaded. The OIDC client secret remains sensitive
and is stored in the Vault-protected Terraform state. The provisioner signs
the XCP-ng AppRole in through Vault to create the synchronized OIDC groups.
Plugin reconciliation runs when configuration or the helper binary changes,
without native drift refresh. Use `-replace=module.oidc.terraform_data.oidc` to reapply
after manual plugin drift.

Native `xenorchestra_acl` resources manage the administrators group's pool
permissions. An import block adopts matching existing ACLs using their
discovered API IDs. The helper only reads these ACLs; it does not change them.
The users group grants login eligibility, with membership refreshed at login.
Per-AppRole resource-set membership and existing VM ownership use direct user
subjects. The Forgejo user receives administration permission on its own VM;
no shared pool-wide view grant is configured.

The helper remains for gaps in the pinned provider: OIDC plugin configuration
and bootstrap, discovery of external identity subjects and synchronized
groups, host registration, prepared VHD template import, and diagnostics.
Resources, ACLs and named infrastructure lookups use the native provider.

The resource-set management page is
[Self Service](https://xoa.xcp-ng.alwaldend.com/#/self). In the deployed XO
source revision `961b505cfb74cbf24aaeb8d61c5613f97e78de2c`, its
[menu entry](https://github.com/vatesfr/xen-orchestra/blob/961b505cfb74cbf24aaeb8d61c5613f97e78de2c/packages/xo-web/src/xo-app/menu/index.js#L298)
requires a global administrator. The
[page](https://github.com/vatesfr/xen-orchestra/blob/961b505cfb74cbf24aaeb8d61c5613f97e78de2c/packages/xo-web/src/xo-app/self/index.js#L697)
also requires `XOA_PLAN > 3`, corresponding to
[Premium or Community](https://github.com/vatesfr/xen-orchestra/blob/961b505cfb74cbf24aaeb8d61c5613f97e78de2c/packages/xo-web/src/common/xoa-plans.js).
The runtime edition has not been verified. Pool-level administrator ACLs do
not satisfy the page's global-administrator requirement.

The [certificate playbook](ansible/README.md) uses Certbot with Vault EAB,
installs XO's Vault CA trust, and configures renewal. It requires appliance
SSH access and inspected HTTPS certificate paths. Initial issuance and
renewal briefly interrupt XO management access, not running guest VMs.

## Commands

Use the packaged SSH target for authorized host inspection:

```sh
bazel run //infra/xcp_ng:ssh -- 'lscpu; lspci -nn'
```

This target uses the host's OpenSSH and `sshpass`, the existing Vault-backed
host password injected as `SSHPASS`, and the host administrator account `root`. The controller
must already trust the host key in its SSH known-hosts file. It bypasses host
SSH configuration files and refuses unknown or changed host keys. Arguments
after `--` are forwarded as the remote command; omitting them opens a session.
The target grants no authority to change host configuration.

The XO server must be connected to an XCP-ng host before discovering
templates or creating VMs. `xo_inspect` prints selected operational metadata
without credentials or plugin configuration:

```sh
XOA_URL=wss://xoa.xcp-ng.alwaldend.com bazel run //infra/xcp_ng:xo_inspect
bazel run //infra/xcp_ng/tf:tf.plan
bazel run //infra/xcp_ng/tf:tf.apply
bazel test //infra/xcp_ng/tf:tf_tests.fmt_test //tools/xo_config/cmd/xo_config:xo_config_test
```

Formatting and helper tests run without live authentication. See
[Forgejo provisioning](../forgejo/tf_setup/README.md) for VM prerequisites.

To register `host1`, store its `xcpng_username` and `xcpng_password` fields
in `secrets/alwaldend.com/vault1/approles/src_infra_xcp_ng/host1`, then run:

```sh
XOA_URL=wss://xoa.xcp-ng.alwaldend.com XCPNG_HOST=192.168.1.213 bazel run //infra/xcp_ng:xo_register_host
```

The command uses the XOA token to register the host and supplies its separate
host credentials through AL. It waits for a connected pool and leaves an
already connected host unchanged. Duplicate registrations are rejected.
`XCPNG_INSECURE=true` explicitly allows the host's bootstrap certificate;
`XOA_INSECURE=true` separately controls verification of XO's certificate.

### Template import

The Fedora and Talos targets both run `xo_config import-template` and default
to VHD for this Xen Orchestra deployment. The CLI converts Fedora's QCOW2
disk with host `qemu-img`. For a compressed raw disk it uses host `xz` first.
It verifies the converted disk contents and prepares files in a private
temporary directory under `TMPDIR` when set. Allow at least 5 GiB of free
space when preparing the Talos image.

Supply `XOA_URL`, `XO_TEMPLATE_SR`, `XO_BASE_TEMPLATE_ID` (a diskless
Generic Linux BIOS template), and `XO_TEMPLATE_NAME` for either image.

For Fedora Cloud, run `bazel run //infra/xcp_ng:xo_import_template` with
`XO_TEMPLATE_SHA256` set to the pinned source QCOW2 digest. If your Xen
Orchestra supports direct QCOW2 uploads, set `XO_TEMPLATE_FORMAT=qcow2`.

### Talos template

Build `//infra/xcp_ng:xo_import_talos_template` to prepare the
[local NoCloud disk](../images/defs/talos_nocloud/README.md) with the Xen
guest agent. Building the target leaves Xen Orchestra unchanged.

To upload it, set `XO_TEMPLATE_NAME` to the template label in the
[Flux resource set](tf/inventory.tf) and run
`bazel run //infra/xcp_ng:xo_import_talos_template`. The importer records
the compressed disk's SHA-256 digest. Reuse the same disk for retries
because filesystem metadata can vary across builders. Import the template
before applying the resource set or provisioning Flux. Supply the machine
YAML through NoCloud when cloning the template.

For an existing prepared image, use `//infra/xcp_ng:xo_import_prepared_template`
with its absolute `XO_TEMPLATE_IMAGE` path, `XO_TEMPLATE_FORMAT`, and
`XO_TEMPLATE_SHA256`. This remains the path for a template originally
imported from a manually prepared VHD and identified by that VHD's digest.

The CLI leaves imported templates unbooted and verifies that the boot disk is
at device 0. For a CLI-converted disk, repeat runs match the source digest
and disk layout. To resume an inspected, empty and halted VM with that same
source marker, supply its exact `XO_TEMPLATE_RESUME_ID`. For a prior
prepared-image import also supply `XO_TEMPLATE_PREVIOUS_FORMAT` and
`XO_TEMPLATE_PREVIOUS_SHA256`.
