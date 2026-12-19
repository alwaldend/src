## Context

The collection already packages pinned executables with al_ansible_role.
Both target hosts provide systemd, FUSE and a managed local account.

## Decisions

Install a client and encrypted configuration per service. Run the mount
in the host namespace, use kernel permission checks for one local account
and allow callers to order dependent units after mount readiness.
Keep backend details, credentials and inventory names outside the role.

## Risks / Trade-offs

The packaged binary targets Linux x86-64. Host-bound credentials require
reconciliation after rotation. Avoid changing an unrelated existing mount.
