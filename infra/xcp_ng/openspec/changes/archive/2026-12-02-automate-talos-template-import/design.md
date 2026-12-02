## Decision

Use the existing import-template operation for both pinned disks. The Fedora
and Talos targets request VHD for the same Xen Orchestra deployment. The CLI
converts a self-contained QCOW2 disk or decompresses and converts a raw.xz
disk, then verifies its contents. Converted templates use the source digest
as their identity because VHD metadata can change between runs.

Offline CLI runs verified the converted VHD and temporary-file cleanup for
both pinned sources. Importer tests verified reuse of a matching template
without XO mutations and rejection of QCOW2 files with external dependencies.

The CLI and shared OIDC library live under tools/xo_config. XCP-ng retains
the deployment targets, credentials, Terraform state, and existing XO markers.
