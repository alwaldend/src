## 1. Workspace permissions

- [x] 1.1 Allow the workspace profile and correct the host documentation.
- [x] 1.2 Verify profile selection and validate the Ansible package and specification.

## 2. Dev1 deployment

- [x] 2.1 Apply only the managed requirements and verify the installed policy.

On 2026-12-12, offline Codex 0.177.3 rejected the Auto workspace request
before the change and accepted it with the candidate and installed policies.
The default remained `host-bot`. The packaged Ansible task changed one file
on the first run and reported zero changes on the second.

## Archive review

The managed requirements allow :workspace explicitly while the Codex defaults
keep host-bot.
