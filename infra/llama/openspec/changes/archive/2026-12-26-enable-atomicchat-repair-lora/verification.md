## Live verification on 2026-12-12

Both cached AD-Q5_K_M shard identifiers matched the published SHA-256 values at the pinned adapter revision. The context rollout installed the adapter and restarted llama.cpp. The adapter endpoint reported one matching path at scale 1. Vision and the 262144-token context remained active.

The authenticated HTTPS UI returned HTML and a chat completion returned the requested word. A second context rollout changed no tasks and skipped the restart.
