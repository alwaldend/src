## Decisions

Bind the mapped Kubernetes User to the built-in `cluster-admin` role. Reject
simultaneous admin access and disabled trust. Reverting the mapping from
`flux-admin:` to `flux:` prevents fresh requests from matching a retained
admin binding after every API server reloads.

## Risks

Talos can retain previously applied inline resources until manifest
synchronization. Changing the username leaves independent grants and
credentials created by the administrator in place.
