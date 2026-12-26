## 1. Provider contracts

- [x] 1.1 Write non-compute Terraform CLI lifecycle and failure fixtures before implementation.
- [x] 1.2 Implement SSH key, environment variable, and team role resources with CRUD and import.
- [x] 1.3 Implement team and generated API-key resources with sensitive state.

## 2. Ownership and SDK integration

- [x] 2.1 Reproduce duplicate-name cleanup and external team deletion before fixing ownership.
- [x] 2.2 Bind team deletion to confirmed creation and account identity; retain management-key cleanup ownership.
- [x] 2.3 Consume the merged SDK Options constructor and verify encoded role-name lifecycle requests.

## 3. Provider-only delivery

- [x] 3.1 Separate provider source, packaging, fixtures, and documentation from Terraform roots and credential wiring.
- [x] 3.2 Select provider acceptance, quality, semantic lint, OpenSpec, and site validation; inspect repeatable artifacts.
- [x] 3.3 Keep publication identity and review outcomes in AL receipts and task evidence.

## 4. Review follow-up

- [x] 4.1 Cover compound launch modes, imports, real drift, and malformed mode responses through Terraform CLI before fixing state normalization.
- [x] 4.2 Share provider-client configuration across resources and the offer data source.
- [x] 4.3 Normalize API launch modes without replacing equivalent configurations; retain behavior evidence and prepare corrected-candidate validation and review.
- [x] 4.4 Separate provider registration, resource lifecycles, data sources, and shared provider data; retain private implementations and verify CLI behavior.
- [x] 4.5 Pass a typed provider-data struct and address immutable-update, deletion-clarity, schema, and validation feedback.
- [x] 4.6 Reproduce incomplete instance metadata and preserve image/disk state on invalid refresh responses.

## 5. Test-root integration

- [x] 5.1 Integrate the dedicated AppRole, injector, isolated backend, and non-compute Terraform root with the merged provider; validate packaging and preserve provider behavior.
- [x] 5.2 Apply and verify the live non-compute root using its generated team credential, after the authorized bootstrap.
- [x] 5.3 Reproduce masked environment reads before preserving their stored values, including import and explicit deletion.
- [x] 5.4 Separate requested and effective role permissions; replace unsupported team SSH keys with a generated test key and verify clean live plans.

## Retire the isolated live test team

- [x] Remove saved-plan execution from the owning test-root target, destroy its test key, marker and role interactively before revoking its credential, and remove the retired live root. Preserve offline provider acceptance coverage.

## Current behavior at archive

Provider team and ownership fixtures retain lifecycle, escaped roles,
launch-mode and drift coverage. The README confirms retirement of the live
test root.
