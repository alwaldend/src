## Context

The dedicated VM was the only reason for the additional inventory. The
AppRole's own NAS storage and quota come from the standard resource set.

## Decisions

Remove the ingress entry from the optional inventory. Reconcile only the
ingress set after guest deletion. The storage module also plans repositories
for three newly added AppRoles. Exclude those pending additions during this
stage and restore normal discovery before the final plan.

## Risks

Confirm that exactly three objects leave the set, its subject remains, and
the provider proposes no replacement or unrelated provisioning.
