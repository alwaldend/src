## Decision

Use a Terraform `removed` block with `destroy = false` for `yandex_compute_instance.host`. This handles a stale state entry and avoids a provider delete if an instance exists at the old binding. Remove the VM address output and the unused cloud-init build input. Keep the existing addresses for the supporting resources.
