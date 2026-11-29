## Context

F-Droid clients trust the repository signing certificate. Replacing that certificate changes the repository identity for existing clients.

## Decisions

Use the existing AL injector, Vault AppRole module, and pinned F-Droid wrapper. Generate a PKCS#12 key using `keytool` from the pinned Bazel JDK and persist its base64 encoding and password in one Vault KV v2 entry. The initializer uses a create-only Vault operation. The signing target injects a private temporary keystore and supplies its password through the F-Droid environment configuration.

Using the download host for signing would place the repository key on a public machine. A disposable key per release would break repository trust. Proceed with the stable Vault-backed key and local signing. APKs already carry their own Android signatures when added to the repository.

Generate the v2 client index at publication time from the repository rule's
app metadata targets. Fetch the published index from the configured
`repo_url` by default. Verify its signed entry point with the existing
repository key and hash each retained APK against the index. Local APK
arguments select the apps being
redeployed. Compare their code, hash, and signing identity against deployed
versions before accepting the candidate. Publishers can disable the fetch
when supplying all APKs locally.

## Verification

Exercise initialization without a production write. Check a repeated write request retains create-only semantics. Verify a signed index with a disposable key and confirm that the signer certificate matches that key. Check that signing inputs remain outside the public repository tree.

The signing target assembles private staging from Bazel runfiles and the
selected local or published APKs. It compares the generated index with the
prior index and discards output when releases and metadata are identical.
Publish the signed entry point, index, matching APKs, and referenced files
as one tree. Before selection the publisher checks the live index against
the baseline reported by the signing command. Bazel renders the icon from
the shared SVG with the pinned browser.
