## Context

The NoCloud image provisions new VMs. The running OS accepts an installer through the Talos management API.

## Decisions

Ignore template drift on existing VMs. Keep deliberate VM replacement, etcd bootstrap and Kubernetes upgrades separate. Use the pinned talosctl client with the existing Vault reader. The pinned Terraform provider's talos_machine resource would apply the entire machine configuration on adoption, widening the scope of a patch.

## Risks and recovery

Check both nodes before changing either. Stop on any failure. A retry skips nodes already at the target after verifying health and the Xen guest agent. A single control plane cannot provide continuous API availability during reboot.

## Installer source

The Images project builds the NoCloud installer with the approved Sidero Labs installer-base input. Forgejo serves the reviewed digest. The upgrade workflow uses the Images inventory and the site CA for both nodes.
