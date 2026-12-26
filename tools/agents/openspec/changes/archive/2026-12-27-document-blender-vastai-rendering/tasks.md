## 1. Remote rendering

- [x] 1.1 Cover GPU selection, interrupted work and local revisions in evaluation cases.
- [x] 1.2 Document the rental workflow and check it against the Blender runbook.
- [x] 1.3 Validate the packaged skill, evaluation configuration and discovery.

## Verification

The skill, discovery, Buildifier and offline Promptfoo checks passed.
The pinned Blender CLI rendered frame 42 of a temporary scene using the
example's options with CPU substituted for OptiX. The output was a
192 × 108 PNG and the scene hash was unchanged. No GPU was rented.

In a simulated disconnect, an agent checked for a surviving job and a
good remote copy of a damaged download before proposing a rerender.
It kept the title edit local. The offline checks validate configuration
only.
