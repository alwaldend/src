# Xen Orchestra runner cache

Bootstrap a matching runner-cache SMB storage repository with the packaged
Xen Orchestra configuration executable. Terraform protects its bootstrap
resource from destruction. The caller can read the storage repository
through the Xen Orchestra provider after bootstrap.
