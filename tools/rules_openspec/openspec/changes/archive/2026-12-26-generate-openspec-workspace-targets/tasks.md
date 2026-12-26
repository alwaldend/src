## Implementation

- [x] Implement owner-local validation and the Gazelle extension.
- [x] Generate and migrate the workspace packages, including their standalone module declarations.
- [x] Remove the central validation targets and inventory projection, and update the documentation and skill.
- [x] Verify generation, current and archived validation, and the affected repository checks.

## Archive review

The extension now lives in tools/openspec_gazelle. Its fixtures verify config
discovery, preservation of manual attributes and idempotent regeneration.
