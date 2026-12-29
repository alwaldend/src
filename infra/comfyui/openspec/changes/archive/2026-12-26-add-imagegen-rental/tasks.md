## 1. Implementation

- [x] 1.1 Implement the declared behavior and owning documentation.
- [x] 1.2 Verify offline behavior and preserve repeatable evidence.

## 2. Delivery

- [x] 2.1 Complete formatting, semantic lint, repository quality, and local review.
- [x] 2.2 Prepare the checked candidate for guarded publication; the delivery receipt owns publication state.

## 3. Dedicated team credential

- [x] 3.1 Add an independent alwaldend API-key creation and regular-user Vault-storage root, with offline checks; remove the shared-key policy grant.
- [x] 3.2 Create and store the credential through an interactive reviewed apply after the Vault session is renewed; verify a no-change plan without renting a GPU.

## 4. Component ownership

- [x] 4.1 Consume the image resolver from tools/vastai and the dedicated key from infra/vastai; retain only rental and credential-read configuration here.

## 5. Default checkpoint

- [x] 5.1 Configure the explicitly approved Juggernaut XL v9 publisher checkpoint in the rental's Terraform defaults and document overrides.
- [x] 5.2 Verify the fixed-revision public URL, existing download-manifest behavior, and offline rental checks without renting capacity.

## 6. Direct image tag and authorized rental

- [x] 6.1 Replace dynamic image discovery with a direct published tag and remove unused provider/tool wiring.
- [x] 6.2 Review security/privacy and validate the deployment candidate before creating capacity.
- [x] 6.3 Rent one matching instance through the owning interactive apply, verify its observed HTTPS endpoint and authentication, and report its URL and Vault login reference.

## 7. Chroma replacement

- [x] 7.1 Configure Chroma1-HD and its publisher-recommended T5 encoder and VAE, selecting them in Forge.
- [x] 7.2 Validate and review the candidate, then replace the rental through the owning interactive apply. The user explicitly confirmed that no local files need preservation.
- [x] 7.3 Verify HTTPS authentication and model availability on the replacement; report the new endpoint and retained Vault login reference. The user requested immediate deployment and will evaluate generation interactively.

## 8. ComfyUI and Chroma Flash source update

- [x] 8.1 Replace the Forge consumer with the ComfyUI module and full Chroma1-HD-Flash checkpoint, retaining T5, VAE and Vault ownership.
- [x] 8.2 Publish the concise dark architecture diagram with correct actor, Vault retrieval, Vast instance and native model provisioner boundaries.
- [x] 8.3 Validate and prepare the source for guarded PR publication without creating another rental; the delivery receipt owns publication state.

## 9. Ready workflows and authorized ComfyUI deployment

- [x] 9.1 Supply native text-to-image and reference-image img2img workflows with the declared Chroma Flash, T5 and VAE filenames.
- [x] 9.2 Review the fresh interactive plan and rent the explicitly requested instance, retaining login and host constraints.
- [x] 9.3 Verify trusted HTTPS, authentication, native model/workflow availability and a representative inference result.
- [x] 9.4 Rebase after deployment, complete source validation/review and prepare guarded publication of the workflow follow-up.

## 10. Reference-style behavior correction

- [x] 10.1 Reproduce the ignored-reference failure with fixed prompt/seed and guide-on/off comparisons; inspect the approved pack's required model patch.
- [x] 10.2 Correct the native workflow using the existing approved node pack and update its deployed user document without recreating the rental or disturbing user files.
- [x] 10.3 Verify that reference changes affect generation, document the limits, and deliver the corrected PR candidate.

## 11. Native Qwen reference generation

- [x] 11.1 Select the requested Qwen-Image-Edit-2511 bundle and native one-/two-reference graphs, with neutral prompts and no additional custom nodes.

The planned Qwen live replacement and inference acceptance were superseded by
the user's teardown and fresh-IaC request. They were not performed; the native
workflow defaults remain available for a later authorized deployment.

## 12. Infrastructure ownership and full teardown

- [x] 12.1 Destroy the legacy rental, generated login, dedicated team API key and obsolete delivery permission through owning interactive applies.
- [x] 12.2 Move the component and maintained change to infra/image_gen with an independent AppRole, KV namespace and fresh backend.
- [x] 12.3 Wire team issuance into the component's exact key entry and remove personal credential/state references from active configuration.
- [x] 12.4 Validate source, representative diagram and native workflow structure without deploying replacement resources.
- [x] 12.5 Review the new desired state and prepare it for guarded publication; delivery receipts own publication and remote-review state.

## 13. Credential-only deployment

- [x] 13.1 Apply the merged AppRole/policies and dedicated key through owning scoped interactive workflows.
- [x] 13.2 Apply only password and web-login resources, retaining the password after correcting metadata access; create no instance.
- [x] 13.3 Verify credential access and absence of a rental, then record the sanitized receipt.

## 14. Authorized rental and Qwen acceptance

- [x] 14.1 Review and apply one rental with unchanged credentials and existing Secure Cloud/VRAM/price constraints.
- [x] 14.2 Verify TLS/authentication, native model/node availability, and both staged workflows.
- [x] 14.3 Execute both workflows with neutral character/style references; inspect prompt, character and style behavior and correct in-scope defects.
- [x] 14.4 Refresh connection outputs through the owning workflow and deliver sanitized acceptance evidence.

## 15. Requested rental release

- [x] 15.1 Destroy only the current rental through its owning reviewed apply and clear connection outputs through refresh-only apply.
- [x] 15.2 Verify the instance is absent and retain the component identity, credentials and reusable IaC.
- [x] 15.3 Update current deployment status and prepare the sanitized release record for delivery.

## 16. Selectable profiles and authenticated CLI

- [x] 16.1 Add the approved packaged CLI target with Vault login and Terraform endpoint discovery.
- [x] 16.2 Preserve Qwen as a profile and add FLUX.2 klein 9B with matching native reference workflows.
- [x] 16.3 Validate source and download access before renting one Flux instance through the reviewed owning apply.
- [x] 16.4 Verify authenticated CLI execution and neutral reference generation, and deliver sanitized evidence.
- [x] 16.5 Supply a first-party prompt sequence node and workflows for both profiles; verify prompt splitting and paired filename ordering offline.
- [x] 16.6 Execute a neutral three-prompt workflow on the GPU and verify one numbered image per prompt with shared references.

## 17. Base checkpoint replacement

- [x] 17.1 Destroy the current rental through its owning reviewed apply and clear connection outputs, retaining component credentials.
- [x] 17.2 Pin the approved FLUX.2 klein Base 9B FP8 checkpoint and update all three Flux workflows to native Base conditioning, 50 steps and CFG 4.
- [x] 17.3 Validate the source and verify gated model download access before creating paid capacity.
- [x] 17.4 Create the requested Base rental through its reviewed apply; stop workflow acceptance when the operator subsequently requests destruction.
- [x] 17.5 Prepare the checked source update and sanitized teardown status for guarded publication; delivery receipts own publication state.
- [x] 17.6 Wire an opt-in 96 GB hardware preset and owning targets without selecting it for deployment.

- [x] 17.7 Destroy the brief Base rental and clear its connection outputs, retaining credentials and source; no inference jobs were submitted.

## 18. ComfyUI tools relocation

- [x] 18.1 Consume custom nodes and workflows from projects/comfyui_tools; keep the CLI in tools/comfyui and verify Terraform packaging offline.

- [x] 18.2 Include the Prompt Sequence browser script through the native provisioner and verify the staged asset without renting.

## 19. Externally supplied model token

- [x] 19.1 Relinquish the redundant root's Terraform ownership through a reviewed removed block with destroy=false; verify the token entry is retained.
- [x] 19.2 Remove the completed transition, verify a no-change plan, then delete the token-writing root and its unused authentication/backend wiring.
- [x] 19.3 Document manual or external-IaC token ownership and verify the rental still reads the existing entry through offline checks; prepare the reviewed cleanup for publication.

## 20. Single JSON configuration

- [x] 20.1 Move image, model definitions, hardware presets and selected profiles into config.json; remove root variables, the tfvars preset and duplicate high-memory targets. Verify the existing mocked-provider checks read the packaged JSON.
- [x] 20.2 Update operator instructions and review the selected defaults and all profile contents against the previous candidate before publication; do not rent.

## 21. Restore Juggernaut

- [x] 21.1 Restore the previously approved Juggernaut XL v9 checkpoint at its existing revision as the default JSON profile, retaining Flux/Qwen options and hardware constraints.
- [x] 21.2 Supply neutral native SDXL text-to-image, image-to-image and prompt-sequence workflows; verify model paths, node types and graph links without renting.
- [x] 21.3 Document style-prompting and img2img limits, complete source validation and review, and prepare the follow-up for publication. No deployment is authorized.

- [x] 21.4 Restore the previously approved RES4LYF revision and unchanged requirements only for Juggernaut; stage matching style-reference and style-sequence graphs without a rental.

## 22. Generated workflow inputs

- [x] 22.1 Consume native workflow outputs from the shared Libsonnet build and grant its generator access only to public config.json, retaining the existing Terraform paths and offline behavior.

## 23. Authorized Juggernaut rental

- [x] 23.1 Repair the startup transport limit through the owning module/provider, review the full interactive plan and create one standard rental.
- [x] 23.2 Refresh connection outputs and verify authenticated ComfyUI and the configured checkpoint without reading user content or generating images.

## 24. Editor and multi-reference source update

- [x] 24.1 Stop staging the retired prompt editor and include the approved IP-Adapter Plus pack, adapter weights, CLIP vision encoder and two native multi-reference workflows in the Juggernaut profile.
- [x] 24.2 Validate source, generated assets and provisioning without accessing or modifying the rental while the operator uses it.

## 25. Authorized replacement

- [x] 25.1 Destroy only the current instance through its reviewed targeted apply after the operator ends use.
- [x] 25.2 Apply the completed source through the full reviewed rental plan and verify the replacement endpoint and configured runtime.
- [x] 25.3 Run all seven selected workflows on the replacement GPU with neutral fixtures; verify 13 outputs and both corrected style paths.

## 26. FLUX.2 dev replacement

- [x] 26.1 Destroy the Juggernaut instance through its reviewed instance-scoped apply after the operator explicitly requests replacement.
- [x] 26.2 Add the requested publisher-pinned FLUX.2 dev 32B FP8 bundle and native workflows, selecting the existing 96 GB hardware profile for the first run.
- [x] 26.3 Validate source and review the full interactive rental plan, retaining Secure Cloud, verified-host and HTTPS authentication controls.
- [x] 26.4 Deploy the replacement and provide its observed URL; stop all further rental access when the operator begins use, recording the unperformed acceptance checks.

## 27. Full Chroma on the earlier 48 GB GPU

- [x] 27.1 Restore the previously approved full Chroma1-HD, FP16 T5 and FLUX VAE bundle as a selectable profile; select RTX PRO 5000 Blackwell with 48 GB nominal VRAM, verified Secure Cloud and the existing USD 1/hour ceiling.
- [x] 27.2 Package model-appropriate native and approved RES4LYF reference workflows, including prompt sequences, and validate the selected startup offline.
- [x] 27.3 Review the owning interactive apply and deploy one matching instance, retaining component credentials and all exposure controls.
- [x] 27.4 Verify trusted HTTPS and execute the selected workflows using neutral fixtures; inspect outputs and record execution, reference limits, timings and the endpoint.
- [x] 27.5 Validate improved Chroma style settings and the requested per-prompt chained GIF workflow on an ephemeral test rental, then save results and destroy it promptly.

## 28. Additional approved model profiles

- [x] 28.1 Verify publisher revisions and checkpoint types for the explicitly approved NoobAI-XL 1.1, Illustrious XL v2.0-STABLE and HiDream-I1 Full 17B bundles.
- [x] 28.2 Add selectable profiles using one shared asset registry for model files and approved node sources; preserve the selected Chroma profile and existing asset selections.
- [x] 28.3 Validate every profile's packaged workflow/model destinations through offline Terraform fixtures, document memory/offload limits, and prepare the source PR without renting or deploying an instance; delivery receipts own publication state.

## 29. NoobAI sequence App

- [x] Select the source/sketch edit and painted-mask graphs/Apps using existing weights; verify their packaged installation in the local-only fixture.

- [x] 29.1 Stage the first-party still-sequence module and generated NoobAI App only for the matching workflow; verify packaging and startup size offline.
- [x] 29.2 Document scene breaks, continuation and import, preserving the selected MOSS profile and leaving the live rental untouched.

## 30. Authorized NoobAI 96 GB demonstration

- [x] 30.1 Select NoobAI and the existing 96 GB profile, verify its GIF-enabled App packaging and document the source-defined default demonstration.
- [x] 30.2 Review the owning interactive Terraform apply plan and deploy the requested NoobAI rental, preserving credentials and exposure controls.
- [x] 30.3 Verify HTTPS, execute and inspect the default two-scene example, save its outputs and provide the endpoint. Leave the rental running at the operator's explicit request.
- [x] 30.4 Install the explicitly approved NoobAI Canny checkpoint, updated node and App through a checked-in Ansible update, preserving instance 60693791 and its outputs.
- [x] 30.5 Install the reviewed interpolation-cancellation correction through the same updater with workflow copies skipped; verify the node hash and interface while preserving later App edits and inspecting only aggregate idle counts.
- [x] 30.6 Package separate reference and scene-composer graph/App pairs with the same node source and existing model pins; preserve later live App edits, retention and the single combined-GIF contract.

## 31. Ansible application ownership

- [x] 31.1 Move every selected profile asset to the shared comfyui_tools role and remove application payloads from rental startup.
- [x] 31.2 Parameterize the workspace, preserve update safety and workflow edits, and validate locally without deployment.

- [x] 31.3 Reduce the playbook to loading configuration and invoking comfyui_tools; move optional model-token access into AL injection and validate public/gated entry points without live authentication.

- [x] 31.4 Translate JSON into ordinary role variables in the playbook and remove the role's registry-specific interface; verify the complete local deployment fixture.

- [x] 31.5 Document rental SSH host-key verification and task-local pinning in the Ansible runbook, including the direct and proxy first-use cross-check.

## Current behavior at archive

Terraform gates rental creation on the Vault login. configuration.jsonnet now
derives downloads from the shared catalog and Ansible installs the assets.
