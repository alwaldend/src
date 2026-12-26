## Context

The running guest exposes the Xen balloon interface. The requested minimum
allows up to 12 GiB of reclamation. It does not force immediate reclamation.

## Decisions

Set the explicit 4096 MiB floor and preserve the 16384 MiB ceiling.
Review the full plan for any other changes before applying.

## Risks

The runner has experienced out-of-memory kills. Builds can exceed the
minimum, and Bazel's scheduling budget is not a hard limit. Check memory
pressure during builds. To restore fixed RAM, set the floor back to 16384
MiB and review the owning Terraform plan before an authorized apply.
