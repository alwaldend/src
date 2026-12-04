## Design

Build an HTTPS-only Nanos profile from the embedded Go website. Mount a named TFS volume at `/data`, check its marker, and store the Vault ACME cache there. On first storage creation the Terraform helper requests the one-time binding through the project AppRole and stages it inside the private TFS disk. The guest removes the binding after issuance. The permanent VM serves `alwaldend.com` and redirects HTTPS `www.alwaldend.com` requests to it. DC1 DNS directs Vault's TLS-ALPN-01 validation and local website traffic to this VM.

Bazel publishes verified boot VDIs to the site's storage repository by digest. Terraform selects the published digest during planning and passes the exact VDI ID to the apply helper. The apply provisions the VM and its persistent disk, attaches the selected boot disk, and starts the guest after verifying both positions. Publication and apply use the scoped XO identity and share a per-VM Vault lock. Retain previous boot VDIs for rollback. Bundle the internal CA in the boot image so the guest can verify Vault's certificate.

The Bazel boot build runs a Go command that reads the DNS and Vault defaults, then invokes OPS and `xo_config convert-vhd` directly. It shares the verified disk conversion used for XO template imports and persistent TFS volumes.

Synchronize the guest clock with Vault's existing time source so certificate validation can recover when the hypervisor clock is behind.
