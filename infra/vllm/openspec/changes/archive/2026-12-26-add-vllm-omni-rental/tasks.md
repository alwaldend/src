## 1. Rental

- [x] 1.1 Test and implement private startup and input validation.
- [x] 1.2 Document lifecycle and verify offline.
- [x] 1.3 Add conditional plugin installation, validated GGUF selectors and tool calling.
- [x] 1.4 Centralize deployment settings and test default and named profiles.
- [x] 1.5 Add and test the optional Drama 3 speech profile.

## Verification

Terraform mock tests cover the startup command and invalid inputs.
The provider CLI fixture checks the direct startup request, rejects
public access and verifies SSH forwarding after refresh. The generated script
preserves JSON arguments and stops on setup failure. No live rental,
model download or inference was attempted.

## Archive review

The v0.32.0 worker binds to localhost with SSH access. Terraform tests cover
model selection, GGUF, the tool parser and Drama 3.
