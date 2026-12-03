## 1. Provision Talos

- [x] Wire the template, config drive, and scoped access through Terraform.
- [x] Verify the repository candidate, provision the VM, and check the Talos API.

## 2. Generate Talos configuration through Terraform

- [x] Pin the Talos provider and use it to manage machine secrets, generate the machine and client configurations, and publish the client configuration in Vault.
- [x] Recreate the Flux VM, verify its new VM ID and authenticated Talos version, and confirm the next Terraform plan reports no changes.

## 3. Restrict the Kubernetes API and support a fresh identity

- [x] Render the site settings from Talos YAML templates, limit TCP port `6443` to cluster traffic and the named hosts, and inline the image label in both Terraform roots.
- [x] Retire the K3s bootstrap and SSH tunnel, retain the administrator binding in the Talos configuration, and use the generated endpoint and CA for workload access.
- [x] Verify explicit VM and identity replacement, Vault-backed client authentication, the active port restriction, and convergence of the next plan.

## 4. Bootstrap the control plane

- [x] Add Terraform-managed etcd bootstrap tied to the single control-plane VM. The setup plan for the existing VM proposed only creation of `talos_cluster.flux`.
