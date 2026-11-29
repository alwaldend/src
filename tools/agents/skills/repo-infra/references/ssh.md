# SSH keys

## Identify the key and its purpose

Identify the account or service that holds the corresponding private key
before enrolling a public key. Establish whether the destination should
permit SSH authentication, commit signing, or both. Match public keys by
fingerprint. Titles, comments, and filenames can change independently of the key.

- **Vault user and bot keys.** Vault identity entity metadata holds the SSH
  public key in `sshpubkey`. Resolve the exact entity name in the owning Vault
  Terraform root. The [human identity](../../../../../infra/vault/tf/user_simeonwarren.tf)
  and [bot identity](../../../../../infra/vault/tf/user_simeonwarrenbot.tf) have
  different keys. A reference to the bot means the bot entity even when a human
  operator supplies the API token. Use the checked-in declaration for desired
  state. For live verification by an authorized operator, select just the
  public-key metadata field from the entity response and fingerprint it.
- **Forgejo instance signing key.** Use the public
  [instance signing-key endpoint](https://forgejo.alwaldend.com/api/v1/signing-key.ssh)
  over verified HTTPS. The [Forgejo runbook](../../../../../infra/forgejo/README.md)
  owns the service setup and verification procedure. The Vault record used for
  server signing contains the private key. Use the public endpoint for
  registration, verification, and downstream distribution. Enroll the
  instance key with signing-only usage on destinations that support it.
- **Host trust and certificates.** Use the [public CA snapshots](../../../../../data/ssh/README.md)
  for their documented trust roles. Use the destination's owning SSH target
  and preserve host verification when connecting. See [diagnostics](diagnostics.md).

Inspect an authorized live entity without displaying the entity JSON:

```bash
(
  set -o pipefail
  bazel run //infra/vault -- read -format=json 'identity/entity/name/<entity-name>' |
    jq -er '.data.metadata.sshpubkey' |
    ssh-keygen -lf /dev/stdin
)
```

Replace `<entity-name>` with the exact Vault entity name. Confirm that the
chosen Vault identity can read that entity. A permission error is distinct
from a missing entity or public key.

## Publish public keys for another component

If a consumer needs a Vault-backed public key, publish it to a dedicated KV
entry with a public-key field. Have the key owner publish that entry alongside
its private-key record when it controls key creation. Source the value from
the validated pair or a public canonical source. Choose a namespace writable
by the owning Terraform identity and grant the consumer read access to the
exact KV v2 data path. Check both the writer's and consumer's capabilities
before assuming a path works. Keep access to private-key records with the
component that uses the private key.

In GitLab, distinguish authentication and signing by the account key's usage
scope. If the pinned Terraform provider cannot set the requested scope, use
the [packaged Terraform local-tool pattern](terraform.md#bootstrap-through-a-packaged-local-tool)
and verify the installed scope through the service API. Review the identity,
public key fingerprint, scope, and any planned revocation or replacement.
