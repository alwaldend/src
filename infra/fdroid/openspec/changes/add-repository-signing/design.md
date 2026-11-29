## Context

F-Droid clients trust the repository signing certificate. Replacing that certificate changes the repository identity for existing clients.

## Decisions

Use the existing AL injector, Vault AppRole module, and pinned F-Droid wrapper. Generate a PKCS#12 key using `keytool` from the pinned Bazel JDK and persist its base64 encoding and password in one Vault KV v2 entry. The initializer uses a create-only Vault operation. The signing target injects a private temporary keystore and supplies its password through the F-Droid environment configuration.

Using the download host for signing would place the repository key on a public machine. A disposable key per release would break repository trust. Proceed with the stable Vault-backed key and local signing. APKs already carry their own Android signatures when added to the repository.

Commit the generated v2 client index byte for byte. Publish its signed entry
point, matching APKs, and referenced files as one output tree. The main Hugo site lists Android projects that have yet to publish an APK. The initial
client index is empty.

## Verification

Exercise initialization without a production write. Check a repeated write request retains create-only semantics. Verify a signed index with a disposable key and confirm that the signer certificate matches that key. Check that signing inputs remain outside the public repository tree.

The signing target assembles private staging from Bazel runfiles and the
publisher's release APK directory. Its public output contains only the
generated repository. Bazel renders the icon from the shared SVG with the
existing pinned browser.
