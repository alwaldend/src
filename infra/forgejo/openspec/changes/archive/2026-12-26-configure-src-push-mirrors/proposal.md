## Why

Forgejo is the primary `alwaldend/src` repository, but its GitHub and GitLab
copies need ongoing push synchronization.

## What Changes

- Bootstrap Forgejo native HTTPS push mirrors from a dedicated Terraform root.
  The mirrors use Vault-backed destination tokens and transfer Git LFS objects.
- Synchronize on commits with an eight-hour periodic retry, preserving existing
  matching mirrors and refusing conflicting or ambiguous configuration.
- Limit mirrored refs to the catalog's default branch, weekly release branches,
  and tags. Reconcile existing mirrors through the owning Terraform root.
- Reuse each service's Vault authentication on the controller. Persistent HTTPS
  mirror tokens are separate credentials, not controller API tokens.
- Mirror `alwaldend/src` to the course GitLab project using its own project token.

## Capabilities

### New Capabilities

- `repository-push-mirrors`: Scoped, repeatable setup of the src mirrors.

### Modified Capabilities

None.

## Impact

Forgejo mirror Terraform packaging and AL configuration, plus catalog consumer
visibility. Use a packaged API tool with the existing dependencies. No host
deployment, repository recreation, branch-policy changes, or key deletion.
