## Context

The seven IQ2_XXS shards total about 249 GB.

## Goals / Non-Goals

Provide space for the download. Keep the 48 GB GPU and offload DeepSeek experts to memory-mapped host storage.

## Decisions

Match the resolved repository before the optional quantization suffix. Use the profile's repository as the single source of its identity.

## Risks / Trade-offs

The first 350 GB offer exceeded USD 1 per hour. Allow USD 1.05 only for this repository. Storage alone cannot guarantee inference.

The running server used 64 workers against a 15.36 CPU quota. Compare capped threads and GPU expert caching in place. Keep the bootstrap arguments stable to preserve the paid rental.

Measure first content separately from reasoning events, prompt processing and
generation. Compare larger physical batches on uncached prompts and use the
available VRAM for experts while retaining headroom for inference.

Use the role's 262144-token default per slot. The 28 GiB GPU expert cache
restored throughput at this context. A prompt switch at 223187 tokens
coincided with a host out-of-memory kill. Set the DeepSeek RAM prompt
cache to zero and verify a context switch and Codex compaction in isolation.
