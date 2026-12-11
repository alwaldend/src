## Context

The pinned ComfyUI image's xFormers kernels rejected masked BF16 attention during an Omni smoke test on compute capability 12.0.

## Decisions

Add `--use-pytorch-cross-attention` to the baseline arguments only when Ansible selects Omni. ComfyUI uses PyTorch attention with this flag. The existing managed argument handler restarts the running service when its arguments change. This keeps the correction in the application stage and uses the existing rental.

Verify the Ansible package, then run one packaged Omni text-to-image job on the authorized rental.
