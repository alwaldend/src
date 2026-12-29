## Context

The previous location shared a directory with standalone shell commands.

## Decisions

Set dev1's managed LOCAL_TOOL_DIR to the account's .cache/alwaldend/tools directory. Keep the runner unchanged.

## Risks / Trade-offs

Clearing the cache makes Bazel fall back to source. Verify the change offline
without modifying a live installation.

## Verification

The packaged Ansible manifest includes the workstation and runner configs.
The workstation points at the requested empty cache and a query selected
no binaries, even with AL present in the shell directory. An isolated populated
cache selected all three. The runner setting is absent. The offline Ansible
syntax test passed and no playbook ran.
