## Why

Completed Terraform reconciliations have left temporary migration blocks in
delivered configuration. The infrastructure procedure must include cleanup.

## What Changes

Require removal of temporary `import`, `moved`, and `removed` blocks and
one-time migration resources after the authorized migration. Clean up code
and build inputs used only by the migration. Verify an owning no-change plan
from the final source and reconcile any leftover state-only helper through
an authorized, reviewed apply. Preserve transitions required by pending states.

## Impact

The canonical repo-infra Terraform reference and its offline evaluation cases.
