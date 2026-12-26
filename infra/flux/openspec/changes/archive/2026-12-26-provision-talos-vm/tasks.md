## 1. Provision Talos

- [x] Wire the template, config drive, and scoped access through Terraform.
- [x] Verify the repository candidate, provision the VM, and check the Talos API.

## 2. Generate Talos configuration through Terraform

- [x] Pin the Talos provider and use it to manage machine secrets, generate the machine configurations and client credentials, and publish the client credentials in Vault.
- [x] Recreate the Flux VM, verify its new VM ID and authenticated Talos version, and confirm the next Terraform plan reports no changes.

## 3. Restrict the Kubernetes API and support a fresh identity

- [x] Render the site settings from Talos YAML templates, limit TCP port `6443` to cluster traffic and the named hosts, and inline the image label in both Terraform roots.
- [x] Retire the K3s bootstrap and SSH tunnel, retain the administrator binding in the Talos configuration, and use the generated endpoint and CA for workload access.
- [x] Verify explicit VM and identity replacement, Vault-backed client authentication, the active port restriction, and convergence of the next plan.

## 4. Bootstrap the control plane

- [x] Add Terraform-managed etcd bootstrap tied to the single control-plane VM. The setup plan for the existing VM proposed only creation of `talos_cluster.flux`.

## 5. Configure the node resolver

- [x] Configure the DC1 resolver at first boot and on the running VM. Verified the sole upstream was `192.168.10.1`, the boot ID stayed the same, and the Flux workload identity read its administrator binding and the Ready node through Vault OIDC. The next Terraform plan reported no changes.
- [x] Retire the live resolver provisioner. An offline render with the pinned Talos generator confirmed the same resolver and host DNS forwarding settings in the first-boot configuration.

## 6. Provision a worker

- [x] Supply role-based private DNS and first-boot configurations for `controlplane1` and `worker1` from the existing cluster identity.
- [x] Deploy the DNS records, replace the control-plane VM and its etcd disk, and provision the worker. The private Kubernetes API reported both nodes Ready, the control plane tainted, and the worker uncordoned with no scheduling taints. Both Terraform roots reported no changes.
- [x] Include the Forgejo registry's private CA in the worker's boot configuration.

## 7. Document the architecture

- [x] Publish separate Kubernetes and Flux graphs in the architecture overview. Show component placement on the two Talos VMs and label each arrow with the action its source initiates.

## Current behavior at archive

Both Talos nodes reached Ready and the OIDC workload plan converged. Commit
91086eacb added both gateway addresses to the Kubernetes API firewall rule.
