## 1. Share Android release tooling

- [x] 1.1 Verify the manifest rule and signing commands with both application targets.
- [x] 1.2 Verify that nightly APKs use separate application IDs and keep their compiled entry points.
- [x] 1.3 Build both apps with AL's date-only nightly version and verify their date-based codes and weekly upgrade codes.
- [x] 1.4 Sign APK releases through Vault Transit and verify the original signer certificate on the resulting APK.

## Archive review

Both apps declare owner signing configurations. The manifest stamp adds
.nightly and ApkSigner checks the signed APK certificate.
