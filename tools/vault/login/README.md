---
title: Vault certificate login
description: Go command for Vault login with a PKCS#11 hardware certificate
tags:
  - vault
  - login
---

The Go command authenticates once using the selected hardware certificate, then
atomically replaces `~/.vault-token` with mode `0600`. Authentication or response
validation failures preserve the previous token. Tokens and server response
bodies are never printed. Curl's normal TLS diagnostics and provider PIN prompts
remain visible on stderr; verbose HTTP logging is not enabled.

## Usage

```sh
bazel run //tools/vault/login -- <role-name>
```

The existing AL wrapper injects `VAULT_ADDR` and `VAULT_CACERT` without requiring
an existing Vault token. The address must use HTTPS. The role name is the name
configured in Vault's certificate authentication method.

### Reuse local helpers

To keep the login command independent of compiler downloads across worktrees,
set [the local tool directory](../../local_tools/README.md) in your user
`~/.bazelrc` to the absolute path of `~/.cache/alwaldend/tools`. From a trusted
checkout, run `bazel run //tools/local_tools:cache` to refresh all helpers.
To build only the three needed for certificate login, run these commands.

```sh
bazel run //tools/al:cache
bazel run //tools/al:install_vault_plugin
bazel run //tools/vault/login:install
```

Continue using `bazel run //tools/vault/login -- <role-name>`. The
toolchains select `al`, `al-vault` and `vault-login` independently. Missing
binaries build from source. The wrapper still uses this checkout's connection and CA file.
Running the installed `vault-login` directly bypasses that setup.

Verify the wrapper without contacting Vault or use the second command to
exercise source changes before refreshing the installation.

```sh
bazel run //tools/vault/login -- --help
bazel run --repo_env=LOCAL_TOOL_DIR= //tools/vault/login -- --help
```

### Certificate selection

Automatic discovery ignores trust modules and examines public certificates on
hardware tokens. It excludes CA certificates, expired or not-yet-valid
certificates, and certificates unsuitable for TLS client authentication. It
prefers certificates whose common name or DNS identity matches the role name
(exactly or as the first DNS label), choosing the newest valid matching
certificate. A sole usable hardware certificate can also be selected when the
role has a different name. Selection does not depend on token enumeration order.
The private key is selected by the certificate's object ID; a certificate's
label is not reused as a private-key label.
To override automatic selection, provide the certificate's PKCS#11 URI:

```sh
bazel run //tools/vault/login -- <role-name> \
  --certificate-uri 'pkcs11:token=example;id=%01;type=cert'
```

Automatic mode checks the host curl build before sending the login request.
It selects the legacy PKCS#11 engine for OpenSSL 1.x or for OpenSSL 3.x with
libcurl older than 8.12. Other builds use provider mode.
`--certificate-type ENG` and `--certificate-type PROV` override this check.
The same mode applies to the certificate and private key. Enter the PIN at the
native PKCS#11 prompt in the controlling terminal and keep it out of the URI.

The Go binary invokes the existing host `p11tool` for automatic discovery and
`curl` for PKCS#11 TLS signing. It does not invoke a shell, jq, grep, awk, or tail.
Curl configuration files are disabled for this request; certificate settings,
HTTPS, JSON encoding, bounded response size, and the request timeout are explicit.
Login does not follow redirects or retry. Raw trailing curl arguments have been
replaced by typed options. `--timeout` defaults to one minute; `--token-file`
selects a different destination. Existing symbolic-link destinations are rejected.

## Troubleshooting

Run these checks as the same user and in the same shell as Bazel.

1. If login reports `no currently valid hardware client certificate was found`,
   run `p11tool --list-tokens --batch`. Automatic discovery looks for a
   `Type: Hardware token` entry. If the YubiKey is missing, check reader
   access with `opensc-tool --list-readers` and module registration with
   `p11-kit list-modules` on Linux.
2. Copy the hardware token URL into the first prompt and the expected
   certificate URL from the listing into the second. Compare the validity
   dates with the host's UTC clock. Automatic discovery excludes CA
   certificates and certificates whose usage extensions rule out digital
   signatures or TLS client authentication. The usage extensions are optional.

   ```bash
   read -r -p 'Hardware token URI: ' token_uri
   p11tool --only-urls --list-all-certs --batch "$token_uri"
   read -r -p 'Certificate URI: ' cert_uri
   date -u
   p11tool --export --batch "$cert_uri" |
     openssl x509 -noout -dates -ext basicConstraints,keyUsage,extendedKeyUsage
   ```

3. If discovery still fails, pass the certificate URI directly. If curl
   reports `not supported file type 'PROV' for certificate`, check
   `curl --version` and `curl --engine list`. On an OpenSSL build with a
   working `pkcs11` engine, add `--certificate-type ENG`. Provider mode
   requires a provider-capable curl build and a configured PKCS#11 provider.

   ```bash
   bazel run //tools/vault/login -- '<role-name>' --certificate-uri "$cert_uri"
   ```

Share the token type, certificate dates and usage extensions, curl version,
and error text when reporting a failure. Keep token URIs and serial numbers local.

## Offline validation

```sh
bazel test //tools/vault/login:login_test
bazel build //tools/vault/login
```

The command test uses native-tool fixtures written in Go and synthetic tokens.
It verifies provider/engine selection, hardware and role selection, certificate
validity and usage filtering, response rejection, timeout,
secret-free diagnostics, token preservation, and private atomic replacement.
Its undeclared test outputs contain `login-results.json`. These checks do not
prove a live hardware login; that requires the real certificate and Vault role.
