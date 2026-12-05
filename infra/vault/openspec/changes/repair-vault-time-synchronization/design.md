## Context

The bare-metal host selects Cloudflare directly. Router1 reported upstream synchronization while its LAN replies still advertised an unsynchronized clock. The full Vault playbook includes operations on the Vault service.

## Decisions

Import the role's existing `time.yaml` tasks in a dedicated bare-metal playbook. Keep the existing upstream and verify the Vault service PID and activation time across the deployment.
