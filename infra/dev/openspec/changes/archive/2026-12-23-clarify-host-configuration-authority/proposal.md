## Why

The Codex instructions installed on the development host tell agents to mirror configuration edits into Ansible before handoff. That wording leaves the order of a live edit and its review ambiguous.

## What Changes

State how the repository's infrastructure policy applies to persistent host changes, deployment authorization, and explicit exceptions in the instructions Ansible installs for each Codex home.

## Impact

The shared instruction source in `infra/dev/ansible/files` changes. This documents the existing host-management policy.
