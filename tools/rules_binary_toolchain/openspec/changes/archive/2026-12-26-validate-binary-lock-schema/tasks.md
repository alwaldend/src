## Implementation

- [x] 1. Write behavioral analysis fixtures before changing the parser.
- [x] 2. Validate owned lock fields and migrate obsolete consumer fields.
- [x] 3. Verify constraints, malformed-input failures and existing runtime-file behavior.

## Archive review

The parser checks field names and propagates execution constraints. Analysis
fixtures reject obsolete rules and unknown fields across lock structures.
