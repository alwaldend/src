## 1. Reusable module

- [x] 1.1 Add template and offer inputs, SSH-only startup, forwarding outputs, packaging, and documentation.
- [x] 1.2 Verify the real module through offline Terraform CLI failure cases and lifecycle evidence.

## 2. Delivery

- [x] 2.1 Run formatting, scoped checks, semantic lint, and repository quality checks.
- [x] 2.2 Review the complete candidate and prepare delivery without renting capacity.

## 3. Shared ComfyUI runtime declaration

- [x] 3.1 Extract fixed runtime defaults into one JSON declaration consumed by the existing module and ephemeral evaluator; preserve personal provisioning.
- [x] 3.2 Export the existing startup template for pure offline compilation and verify unchanged module startup behavior.

## 4. Native model patches

- [x] 4.1 Allow the requested USO projector's model_patch download kind and map it to ComfyUI's models/model_patches directory, retaining URL/filename validation.
- [x] 4.2 Verify destinations and startup limits through the existing configured-profile fixture without creating rentals.

## 5. Permanent transfer-price ceiling

- [x] 5.1 Raise both shared transfer-price ceilings to the operator-approved USD 0.04/GB and align current documentation.
- [x] 5.2 Validate Terraform and evaluator consumers offline, preserving hourly, resource and host constraints.

## 6. Native ComfyUI App paths

- [x] 6.1 Accept the native `.app.json` suffix for otherwise-safe runtime JSON paths, retaining traversal rejection; verify real configured-profile staging with the provider fixture.

## 7. Evaluation manifest transport

- [x] 7.1 Accept a compressed public manifest from the evaluation instance environment and verify its expected digest before boot. Preserve inline manifests for Terraform callers.
- [x] 7.2 Exercise the startup fragment against intact, missing and substituted payloads in the offline evaluation fixture. Verify the Terraform module with the provider acceptance fixture.

## Current behavior at archive

vastai_instance uses an explicit image, optional environment-only template and
SSH by default. vastai_offer enforces the current 32 GiB floor and verified
tier.
