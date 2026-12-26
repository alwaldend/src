## 1. Provision and configure

- [x] 1.1 Define the single Xen Orchestra guest and its component authentication.
- [x] 1.2 Add the native OpenCanary role and configure the VM's protocol profile.

## 2. Validate

- [x] 2.1 Check the Terraform and packaged Ansible definitions without live deployment.

## Current behavior at archive

The native role and separate SSH decoy remain. Static networking in 16e0d1714
superseded the DHCP requirement.
