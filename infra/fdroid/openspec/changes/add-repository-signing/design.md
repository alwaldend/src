## Context

F-Droid clients trust the repository signing certificate. Replacing that certificate changes the repository identity for existing clients.

## Decisions

Import the existing private key into Vault Transit and retain the original
certificate. The AL injector supplies the public certificate and scoped Vault
authentication. F-Droid generates unsigned indexes, and the JDK JarSigner API
packages the signed JARs. A JCA provider sends the digests to Transit through
the pinned Vault CLI and checks each signature against the repository
certificate. This uses the JDK's JAR and signature block implementation.
APKs already carry their own Android signatures when added to the repository.

Generate the v2 client index at publication time from the repository rule's
app metadata targets. Fetch the published index from the configured
`repo_url` by default. Verify its signed entry point with the existing
repository certificate and hash each retained APK against the index. Local APK
arguments select the apps being
redeployed. Compare their code, hash, and signing identity against deployed
versions before accepting the candidate. Publishers can disable the fetch
when supplying all APKs locally.

## Verification

Use an isolated Transit service with a disposable key. Verify the signed v2 index and check that the signer rejects a mismatched key,
an invalid previous signature, and service failure. Check that signing inputs
remain outside the public repository tree.

The signing target assembles private staging from Bazel runfiles and the
selected local or published APKs. It compares the generated index with the
prior index and discards output when releases and metadata are identical.
Publish the signed entry point, index, matching APKs, and referenced files
as one tree. Before selection the publisher checks the live index against
the baseline reported by the signing command. Bazel renders the icon from
the shared SVG with the pinned browser.
