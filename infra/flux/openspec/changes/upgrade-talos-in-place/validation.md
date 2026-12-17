## Verification

The mocked Terraform test first saw the new template on existing VMs.
With template drift ignored, both kept their original selection. The
creation assertion still used the selected image.

The Go tests exercise preflight rejection, partial retries, idempotency,
drain and wait flags, and failures during and after a reboot. The first
packaged preflight exposed a missing runfiles environment for the nested
talosctl launcher. Passing the Go runfiles environment fixed it.

The read-only command checked both live nodes on 2026-12-17. Both were
healthy on v1.14.7 with the Xen guest agent and the pinned client selected
v1.14.8. No installer was pulled, node rebooted or Terraform apply run.

## Forgejo source

The packaged check resolved the Forgejo installer anonymously and matched
the pinned digest. Talos accepted a dry run of the registry trust patch on
the control plane. Both nodes remained on v1.14.7. Applying the patch and
upgrading a live node were outside this verification.

## Shared deployment inputs

The Terraform mock provisioned both original node roles using the generated
cluster map. The upgrade runfiles include the installer inventory and
generated policy. The OCI layout is absent from the runfiles action.

## Talos membership

The read-only check discovered both declared members and verified their
roles, private IPv4 addresses, extensions and versions. Neither the generated
upgrade configuration nor its runfiles included the DNS inventory. The
Terraform mock still provisioned both node roles with static networking.

## Credential migration

Terraform mocks checked the four credential fields and the public endpoint.
The new launcher stopped at the missing fields in the existing Vault entry.
A read-only check with the same three Talos fields separated in memory
authenticated both nodes. The AL wrapper also reached the pinned client
with synthetic credentials and rejected the invalid CA. The setup apply
and end-to-end verification with a migrated Vault entry remain pending.
