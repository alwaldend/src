## 1. Deployment

- [x] 1.1 Create a RouterOS user and group, generate a stable password and publish the login in MikroTik-owned Vault storage.
- [x] 1.2 Verify the website DNS plan and effective Vault permissions.

## 2. Group provisioning

- [x] 2.1 Test membership changes and per-AppRole credential isolation.
- [x] 2.2 Move existing users into one API writer group without rotating passwords.
- [x] 2.3 Verify both consumers and document router-wide permissions.

On 2026-12-13 Terraform moved both password resources and updated both users
in place. Both consumers successfully planned with the new credentials before
retiring the old groups and credential copies. Each AppRole could read its own
credential and was denied the other login, old paths and shared DNS credential.
Accounts, website DNS, printer DNS and firewall plans reported no changes.
The targeted Vault rollout excluded unrelated Forgejo and TrueNAS group drift.

## 3. Vault project

- [x] 3.1 Own the provisioner's AppRole and policies in an independent root.
- [x] 3.2 Validate the administrative backend and unchanged access to member credentials.

- [x] 3.3 Select both AppRole lookup options and verify the existing role has no drift.

## Archive review

The API writers module validates unique names and uses stable individual
passwords and AppRole credentials. December 13 checks confirm both logins
converge.
