## 1. Dev1 approval policy

- [x] 1.1 Reproduce the managed policy rejection and allow granular approval selection.
- [x] 1.2 Validate the isolated candidate and packaged Ansible task.
- [x] 1.3 Deploy only the requirements on local dev1 and verify Codex accepts the policy.

Codex 0.177.3 returned `on-request` for T3 Full Access before the change.
The isolated candidate and the installed requirements both returned the
requested granular policy on an ephemeral thread. The isolated response and
shell checks passed. Local Ansible changed one file on dev1, which matched
the packaged source byte for byte.
