## 1. Configure native HTTPS mirrors

- [x] 1.1 Declare the GitHub and GitLab destinations in the repository catalog.
- [x] 1.2 Package the Forgejo API bootstrap in a dedicated Terraform root.
- [x] 1.3 Store destination credentials in Vault and verify both live HTTPS mirrors.
- [x] 1.4 Remove the unused App and SSH mirror configuration paths.
- [x] 1.5 Apply the two pending Terraform state-address moves.
- [x] 1.6 Document the push-mirroring flow in the Forgejo architecture docs.

## 2. Restrict mirrored refs

- [x] 2.1 Configure the trunk and release branch filter on new and existing mirrors.
- [x] 2.2 Verify the bootstrap and filtered push behavior offline.
- [x] 2.3 Apply and verify the filters and pruning on both destinations.

## 3. Mirror Module 3 to the course GitLab instance

- [x] Declare and validate the destination and authenticated ref preflight.
- [x] Apply the mirror and verify the configured destination and filter.
- [x] Move the push-mirror command and tests to the Forgejo tools package.
- [x] Recreate the Module 3 mirror with the replacement project token.
- [x] Run the mirror removal command when Terraform destroys a catalog entry.
- [x] Apply the state inputs for mirrors created before removal support.

## Current behavior at archive

Native mirrors and branch filters were verified. Commit 9b33abbc3 removed the
course mirror but the generic Vault URL and ancestry checks remain.
