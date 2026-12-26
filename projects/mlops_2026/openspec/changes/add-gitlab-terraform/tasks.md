## 1. GitLab Terraform

- [x] 1.1 Package the provider, Vault backend, and token injection.
- [x] 1.2 Document the token write and plan commands.
- [x] 1.3 Package the AppRole within the course project with Vault admin authentication.
- [x] 1.4 Run offline Terraform and OpenSpec checks.
- [x] 1.5 Declare the account SSH keys and their usage scopes.
- [x] 1.6 Verify the Terraform deployment and the GitLab key scopes.
- [x] 1.7 Publish the Forgejo public signing key to a read-only Vault entry.
- [x] 1.8 Replace the initial human key with the Vault bot key after approval.

On 2026-11-29 the Vault admin root published the Forgejo public key and
attached its exact-path read policy. The AppRole could read the public key
and had no access to the private record. After approval, the GitLab apply
created the bot key before removing the initial human key. The GitLab API
confirmed bot authentication and signing, Forgejo signing only, and removal
of the initial key. The follow-up GitLab plan found no changes.

- [x] 1.9 Move publication to Forgejo setup and consume its public-only record.
- [ ] 1.10 Run the authorized Forgejo publication and MLOps read-grant cutover.
- [x] 1.11 Replace the bot key snapshot with a direct Vault entity read.

## Pending acceptance

Task 1.10 remains open. The AppRole guide still requires publication of the
public signing key before the read grant. Confirm authorized cutover and
record the receipt.
