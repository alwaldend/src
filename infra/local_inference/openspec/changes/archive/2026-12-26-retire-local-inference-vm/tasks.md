## 1. Retire the VM

- [x] 1.1 Remove the instance, its address output, and its unused cloud-init input.
- [x] 1.2 Update provisioning and Ansible documentation.
- [x] 1.3 Validate the Terraform plan and OpenSpec change.

## Archive review

Commit 3477dee7a replaced the missing instance with a non-destructive removed
block. The encrypted disk, key, network and DNS zone remain.
