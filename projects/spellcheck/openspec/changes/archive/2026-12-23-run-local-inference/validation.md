# Validation

The Android 15 x86-64 emulator used 6 GiB RAM and a 12 GiB data partition.
Gemma 4 E2B Instruct (2,481,831,936 bytes) matched SHA-256
`3bbd6af6e175fec302cf1a0ebbbf13a0dd15a446215e20abec980042d9f27415`.
The runtime warned about the model's 0.20.0 minimum. LiteRT-LM 0.19.1
initialized on CPU. The model and generated cache used 3 GiB.

The default changed "She hav a catt." to "She has a cat." An override
requesting "Tulip" returned it in the editor and to the caller, preserving
the caller's outer spaces and newline. Reset restored the default correction.
A rapid edit from the previous draft produced "This is a test." for
"Ths is a tst." An invalid file showed an error and retained the draft.

Run the optional inference smoke test in the README on a clean emulator.
To verify cancellation, start the test caller with action Spellcheck,
readonly false and expectCancel true during a cold load. Tap Cancel in the
progress dialog. The test caller reported Selection passed, confirming it
received no replacement. Physical ARM64 execution is unverified.
