## 1. Registration bootstrap

- [x] 1.1 Record failure cases and write isolated CLI and Terraform acceptance coverage before implementation; produce a sanitized result artifact.
- [x] 1.2 Implement the packaged local command with Vault caching, same-name collision checks, bounded requests and redacted diagnostics; pass the acceptance fixture.
- [x] 1.3 Wire the command into the existing service Terraform and document credentials, execution timing, lifecycle and recovery; verify offline validation and packaged inputs.
- [x] 1.4 Derive the existing repository identity from the shared catalog; verify a runner-only interactive plan excludes unrelated protected removals and apply the authorized bootstrap.

## 2. Delivery

- [x] 2.1 Validate owner artifacts, formatting, affected semantic checks and the final diff; record evidence and prepare the reviewed source for publication through al-delivery.

## Archive review

Service Terraform delegates creation to forgejo_runner_registration. Offline
tests and the authorized November registration are documented.
