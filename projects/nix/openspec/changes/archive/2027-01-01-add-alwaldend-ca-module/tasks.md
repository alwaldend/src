## 1. Add the trust module

- [x] 1.1 Confirm the live bundle fails the CA check before importing the module.
- [x] 1.2 Export the module, synchronize the certificate with Bazel and verify the live system trusts both Alwaldend and public CAs.

## 2. Verify consumers

- [x] 2.1 Verify the module works without the Zenbook hardware and rebuild and inspect the ISO.
- [x] 2.2 Document the import and certificate refresh commands and validate the Nix and Bazel checks.

## Evidence

OpenSSL could verify a public CA in the previous live bundle but failed
to verify the Alwaldend server issuer. Both checks passed after the
import on the ARM64 live system and a standalone x86-64 configuration.

The Bazel update produced identical bytes on two runs and the comparison
test passed. The root at the end of the chain matches the repository
root certificate. The ISO and hardware checks passed. The bundle
extracted from the ISO retained every previous trust entry and added
the root, Intermediate CA1 and the server issuer.
