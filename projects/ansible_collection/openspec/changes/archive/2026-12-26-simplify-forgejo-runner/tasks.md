## 1. Acceptance and implementation

- [x] 1.1 Add the local registration/rendering acceptance fixture for the recorded failure cases and inspect its sanitized JSON output.
- [x] 1.2 Simplify defaults, managed paths and registration diagnostics; verify the acceptance fixture and packaged role build.
- [x] 1.3 Document configuration migration, package ownership and the authentication boundary; compare examples with rendered outputs and current callers.

## 2. Integration and delivery

- [x] 2.1 Run owner-local OpenSpec validation, repository quality and affected semantic lint; record results and fixture limits.
- [x] 2.2 Review the complete prepared diff and record findings and delivery evidence; retain exact publication state in the local delivery receipt.

## Current behavior at archive

The installation layout and restart guard remain. Initial registration via
stdin applies only when API credentials are absent after 08f7c36f8 added
identity import.
