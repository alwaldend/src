## Design

Build an HTTPS-only Nanos profile from the embedded Go website. Mount a named TFS volume at `/data`, check its marker, and store the Vault ACME cache there. On first storage creation the Terraform helper requests the one-time binding through the project AppRole and stages it inside the private TFS disk. The guest removes the binding after issuance. The permanent VM serves `alwaldend.com` and redirects HTTPS `www.alwaldend.com` requests to it. DC1 DNS directs Vault's TLS-ALPN-01 validation and local website traffic to this VM.

Terraform prepares the VM and its persistent disk in the website resource set. A fresh VM stays halted until the Bazel deployment command supplies its boot VHD. The deployment command takes an existing image and digest, imports the boot VHD, attaches it, and starts the VM after verifying both disk positions. Both operations use the scoped XO identity and a shared per-VM Vault lock. Stage new boot disks before shutdown and retain previous boot VDIs for rollback. Bundle the internal CA in the boot image so the guest can verify Vault's certificate.

The Bazel boot build runs a Go command that reads the DNS and Vault defaults, then invokes OPS and `xo_config convert-vhd` directly. It shares the verified disk conversion used for XO template imports and persistent TFS volumes.

Synchronize the guest clock with Vault's existing time source so certificate validation can recover when the hypervisor clock is behind.
