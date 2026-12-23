## Why

Forgejo CI fetches its pinned checkout action from the public checkout mirror.
The mirror remains in Terraform state and needs a catalog entry.

## What Changes

Restore the Forgejo-only record for the existing mirror and preserve its
pull-mirror, Actions, and branch deletion settings.
