## Runtime verification

On 2026-12-13 the initial slot check found one idle slot with 262144 tokens.
The context play changed the existing service in place. A second run reported
zero changes. The model API reported 262144 tokens and the properties endpoint
reported two slots. Vision and LoRA checks passed.

To repeat the concurrency check on an idle rental, submit two distinct prompts
to the loopback `/completion` endpoint concurrently with `n_predict` set to 64.
Poll `/slots` during generation. Both slots reported `is_processing` at the
same time and each reported `n_ctx` of 262144. The replies identified slots
0 and 1 and each generated 64 tokens. This checks concurrency and allocation,
not generation quality at the context limit.

The existing Codex profile completed a fresh response and a shell tool round
trip. One response included extra text. A second fresh session returned the
requested word exactly. Codex used fallback model metadata.
