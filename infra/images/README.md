---
title: Images
date: 2026-12-11
description: Build and publication of infrastructure images
---

`infra/images` owns the infrastructure image pins and
[publishing workflows](publish/README.md). The project provides a dedicated
[Vault AppRole](approle/README.md) and Bazel authentication configuration.

Yandex Cloud publishing and bucket management use `//infra/images:al` for
Vault authentication. The `//infra/images:vault` target uses the same identity.
Follow the [storage setup](publish/tf/README.md) before the first publication.

## Image definitions

Each directory under `defs/` owns its upstream pin and Bazel image targets.

- [Fedora Cloud](defs/fedora_cloud/README.md)
- [Talos NoCloud](defs/talos_nocloud/README.md)
- [TrueNAS SCALE](defs/truenas_scale/README.md)
- [XCP-ng](defs/xcp_ng/README.md)

## Build and deploy XCP-ng templates

Fedora Cloud and Talos NoCloud have separate Packer configurations. Both use
`xenserver-iso` from the pinned Vates plugin to install into a new VM and leave
it as a halted template in the XCP-ng pool after a successful build.

Create a Packer variable file for each image with `remote_host`, `iso_url`,
`iso_checksum` (`sha256:HEX`), `iso_sr`, `vm_sr`, `network`, and a unique
`template_name`. Use a build network with DHCP and access to the installer
repositories. The deploy targets obtain the existing XCP-ng host credentials
through Vault. Run from a trusted management network with access to the host
API and SSH.

### Fedora Cloud

Use `Fedora-Server-netinst-x86_64-44-1.7.iso` and its published checksum.
Set `ssh_public_key_file` and `ssh_private_key_file` to absolute paths for a
build-only SSH keypair. Packer attaches Kickstart on a seed CD and discovers
the installed guest through Xen guest tools. The Packer host needs `xorriso`
or `mkisofs` for the seed CD. Packer removes build SSH access and clears
cloud-init state before converting the VM to a template.

```sh
bazel run //infra/images/fedora_cloud/packer:deploy_xcp_ng -- -var-file=/absolute/path/fedora.pkrvars.hcl
```

### Talos NoCloud

Use the Talos v1.14.7 Image Factory `nocloud-amd64.iso` with the Xen guest agent
schematic used by the pinned NoCloud disk. Set `install_address` to the build
VM's IPv4 address, reachable from the Packer host on TCP 50000. The Packer host
needs `xorriso` or `mkisofs` for the NoCloud seed CD. Use a reserved
build address or set `network_config_file` to the absolute path of a NoCloud
`network-config` file for the install VM. Talos installs using the temporary
NoCloud seed and Packer checks that installation completed before shutdown.
Provide the machine configuration through NoCloud when cloning the template.

```sh
bazel run //infra/images/talos_nocloud/packer:deploy_xcp_ng -- -var-file=/absolute/path/talos.pkrvars.hcl
```

Use a new template name for each build. Image selection for existing consumers
remains in the [XCP-ng inventory](../xcp_ng/tf/inventory.tf).
