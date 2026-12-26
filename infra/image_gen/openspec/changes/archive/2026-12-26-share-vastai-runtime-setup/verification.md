## Offline verification

The shared module retains the ComfyUI and Forge module call names and the
existing Vast resource name. Its source directory changes without changing
Terraform's resource addresses. A pinned Terraform console rendered the old
and new ComfyUI startup templates byte-for-byte identically in SSH-only and
HTTPS modes. The same renderer generated a shell-valid llama.cpp startup
script with the selected GGUF identifier, one 128K slot, and loopback port 18000.

The existing Bazel suites ran 17 offline tests across the shared module,
both image wrappers, the image generation Terraform root, the evaluation
workload, packaged Ansible installation, and the three OpenSpec workspaces.
The Ansible fixture exercises the actual image generation playbook against
local model substitutes and checks that repeat installation preserves data.

Live acceptance requires a separately authorized rental and a llama.cpp
health and generation check. No live infrastructure was accessed for these
checks.
