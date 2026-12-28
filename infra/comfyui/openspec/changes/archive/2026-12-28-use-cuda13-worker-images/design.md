## Context

The existing CUDA 12.8 runtime accounts for most of the download.

## Goals / Non-Goals

Run ComfyUI with CUDA 13. Leave active rentals alone.

## Decisions

Pin matching CPython 3.12 wheels using the Torch distribution metadata. Use the shared worker packaging default. Keep the model downloads and secret delivery unchanged.

## Risks / Trade-offs

The new worker requires a CUDA 13 host and a container engine that accepts Zstandard layers. Check the layer manifest, Torch version, native imports, profile staging, frontend and SSH. Verify the replacement digest on Docker Hub before retiring the old tag.

## Verification

Docker Hub serves `alwaldend/infra_image_gen:0.44.0-3` at
`sha256:5b40666428318dd430af7df337cdf5b2c5790f5fff3bb8a62704f1b9a86c04c5`.
The 13 layers total 3,207,779,294 bytes. The publisher verified the digest.
An anonymous registry read verified the manifest, configuration descriptor
and all layer sizes and digests. After the upload credential was denied
deletion, the Docker administrator retired only the checked `0.44.0-2` tag.
The registry returned 404 for that tag and retained the new digest.

The offline worker accepted a loopback SSH login, reported CUDA 13.0 and
loaded the frontend and 690 native nodes. Both profile environments loaded
all required node classes across 18 profiles. The worker test staged the
workflow catalog for each profile. No GPU rental or live inference was run.
