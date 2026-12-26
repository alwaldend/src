## 1. Define and implement the field list

- [x] 1.1 Write browser and backend checks first for the design's failure cases, then implement automatically growing inline fields and verify focus, ordered serialization and workflow reload.
- [x] 1.2 Support validated JSON arrays while retaining line and blank-line inputs; verify the existing node behavior test plus malformed, non-string and empty inputs.

## 2. Package and deliver

- [x] 2.1 Stage approved first-party web scripts with the native provisioner and verify the packaged Terraform payload and whitelist offline.
- [x] 2.2 Update usage documentation, pass project checks and complete candidate review before source publication; report fixture coverage separately from rental validation.

## 3. Node duplication

- [x] 3.1 Extend the existing browser fixture to restore an edited node without the graph-loading hook and demonstrate the clone failure before changing code.
- [x] 3.2 Render restored fields after synchronous widget restoration completes; verify duplication preserves separate prompts, order, multiline text and subsequent edits.

## 4. Restore the native editor

- [x] 4.1 Remove the custom DOM editor, its browser fixture and rental browser-asset wiring; retain ComfyUI's native multiline widget and compatibility with saved inputs.
- [x] 4.2 Verify blank-line omission, workflow generation and packaged rental inputs; document that the running rental is not changed while the operator uses it.

## Archive review

Prompt Sequence uses a native multiline STRING with line, blank-line and JSON
parsing. Tests verify ordering and invalid inputs (a369139e4).
