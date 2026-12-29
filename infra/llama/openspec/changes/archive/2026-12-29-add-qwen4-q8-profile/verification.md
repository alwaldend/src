## Offline checks

Before implementation, the Terraform fixture rejected the unknown
`atomicchat-qwen4-q8` selector. After implementation, all 21 cases passed
in `//infra/llama/tf_setup:tf_tests.test_test`. The Q8 cases check both
companion files, one slot at 262144 and 131072 tokens, and the original
two slots for a direct repository identifier. The default case checks Q5.

## Live rental on 2026-12-29

With `TF_VAR_model=atomicchat-qwen4-q8`, the interactive
`//infra/llama/tf_setup:tf.rent` created one RTX A6000 rental. The
subsequent `//infra/llama/tf_setup:tf.plan` reported no changes.

Strict host verification stopped the first TLS transfer. The worker's
Ed25519 fingerprint matched the independent Vast.ai instance log.
One retry stopped at the approval prompt because a background process
group could not read the terminal. The foreground retry installed TLS
and published the endpoint without replacing the GPU. The rental guide
now covers both recovery steps.

At 06:34 UTC the authenticated UI returned HTML and health returned
`ok`. Anonymous requests returned HTTP 401. The IP certificate verified
with the repository CA chain. Both cached shard identifiers and byte counts
matched AtomicChat revision `15a106ab34b68be0f4198355b9292c4d92fa9a3b`.

To repeat the checks over authenticated HTTPS on an idle rental:

- Inspect `/v1/models`, `/props` and `/lora-adapters`. Build b13578 reported
  Q8_0, one slot with 262144 tokens, vision and one repair adapter at scale 1.
  After load, `nvidia-smi` reported 43262 of 49140 MiB in use.
- Send the prompt below to `/completion` at temperature 0 with
  `cache_prompt=false`, `n_predict=96` and a newline stop. Slot 0 returned
  3 through 25 in order at about 100 tokens/s. This short run checks
  generation only. Full-window quality and a Q5 comparison remain untested.

  ```text
  List the first 25 positive integers in ascending order, separated by commas. 1, 2,
  ```

- Send separate solid blue and red 320 × 320 PNGs to `/v1/chat/completions`
  with thinking disabled and temperature 0. With the prompt "Identify the
  color of this square. Answer with a single lowercase color name." the
  answers were `blue` and `red`. An earlier 128 × 128 test identified red
  but included an extra word.
