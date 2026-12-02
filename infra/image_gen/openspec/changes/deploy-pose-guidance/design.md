## Decisions

Consume the collection's existing Bazel target in the deployment package.
The pinned ComfyUI image picker lists the top level of its input directory.
Install each PNG as `input/openposes_<stem>.png` and its editable keypoints
as `input/openposes/<stem>.json` alongside the saved pose workflows.
The workflow catalog owns which
models, adapters and saved graphs belong to each profile.
