## Context

The Heal profile supplies the denoiser and shared encoder and VAE. The MOSS profile already owns the SFT pose and editing assets.

## Goals / Non-Goals

Compare the existing pinned checkpoints within one installation. Retain the current rental defaults.

## Decisions

Reuse model registry downloads and the existing OpenPoses archive. Run offline packaging checks before provisioning one temporary GPU through the existing Terraform root and installing the selected profile through Ansible.

## Risks / Trade-offs

Inspect asset selection and the live loader choices. Check the rental plan for unrelated resources, preserve the results locally and release only the trial rental.

## Live trial

On 2026-12-12 the 48 GB RTX PRO 5000 profile ran ComfyUI 0.44.0.
The Heal installation staged 20 workflow files, seven model assets and
46 skeleton PNG and JSON pairs. The live loader offered Heal, SFT and
Base. The local installation fixture checked the packaged contents and
preservation of an existing upload.

The [station trial](../../../../../../projects/comfyui_tools/openspec/changes/archive/2026-12-26-add-moss-reference-storyboards/design.md)
compared Heal and SFT edits and used SFT pose control with Heal editing.
The initial four storyboard files matched the installed SHA-256 digests.
After revising the sequence scales and example prompts, the authenticated
CLI rendered the generated App files directly. The sequence returned
ordered PNGs, a scroll preview and a ZIP with prompt and API manifests.
Base was available in the selector but was not sampled. The interactive
ComfyUI browser interface was not tested.

For long renders, a local shell status may arrive before the remote job
finishes. Some local sessions returned 143 while their native prompt IDs
remained active or retrievable. Reconcile the render receipt and
`jobs status` before using `download`. The outputs were recovered without
resubmitting the jobs.

The scoped Terraform release removed one trial instance and retained the
pre-existing login resources. A provider lookup confirmed the instance was
absent. Terraform still reported the expired connection outputs after the
targeted release. Automatic approval review declined a follow-up refresh
because it would write live state outside the authorized rental operation.
