## 1. Assemble and check the disk

- [x] 1.1 Test the disk layout, contents and failure cases.
- [x] 1.2 Implement the builder and document the Bazel targets.
- [x] 1.3 Build the full disk and independently verify the result.

## 2. Organize GrapheneBook tools

- [x] 2.1 Combine the image builders and move the launcher to its own tool.
- [x] 2.2 Add project-local Bazel rules and share repeated target wiring.
- [x] 2.3 Verify Soong actions, public targets, launcher and image contents.

## Verification

The small fixtures cover both GPT copies and their checksums, sparse fill
and skipped blocks, and rejection of missing or broken inputs.

Bazel selected cold Soong state on this machine. For the full assembly test,
a temporary package overlay supplied the ten completed desktop outputs.
Action inspection separately verified the normal dependency on `:desktop`.
The Bazel action and a direct builder run produced identical 17,550,606,336-byte
disks. `sfdisk --verify` reported 19 partitions with no errors. Both 8 GiB
partitions matched independent expansion by the Android build's simg2img.
All source hashes were unchanged. Firmware boot was outside this check.

After the tool and rule changes, both images matched their original bytes.
Bazel analysis confirmed that all seven Soong actions retained their keys
and worker arguments. The kernel and Cuttlefish CLI tests passed. The
launcher check used the completed host archive and desktop outputs to
compare the generated offline command and verify help without starting a VM.
