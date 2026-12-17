## Retirement

Remove the DC1 website DNS overrides before retiring the VM. Verify the
project ownership marker, selected boot digest, persistent disk and both
attachments. Remove only the confirmed VM, retaining its disks. Reconcile
the Terraform state before removing the one-time action and local root.
