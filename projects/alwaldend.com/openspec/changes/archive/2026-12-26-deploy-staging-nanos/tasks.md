## 1. Staging

- [x] 1.1 Build and check the staging guest and labeled state image.
- [x] 1.2 Publish and provision the guest with retained storage.
- [x] 1.3 Verify boot, switch staging DNS and verify HTTPS.

## Acceptance

On 2026-12-13 the corrected guest retained the original state disk. The
staging name passed direct TLS 1.3 hostname verification with a Let's Encrypt
certificate. SHA-256 of the live homepage, projects index and docs index
matched the packaged render. The VM and DNS plans reported no changes.
The production homepage returned HTTP 200.

The shared Bazel cache ran out of space. A workspace-local output base and
disk cache completed the build without clearing shared data. Run interactive
Terraform through a foreground timeout so the confirmation prompt can read
the terminal.

## Website DNS

- [x] Move production and staging routing to the website and use a dedicated DC1 account.
- [x] Retire the unused public Pages address pair and verify the site names.

- [x] Use the website AppRole's generated API writer login for DC1 DNS.

## Archive review

Staging retains its own ACME disk and DNS writer. The rollout verified trusted
HTTPS, rendered hashes and unchanged production.
