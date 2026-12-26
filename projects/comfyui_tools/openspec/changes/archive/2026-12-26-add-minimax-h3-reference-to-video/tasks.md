## 1. Workflow and profile

- [x] 1.1 Register the pinned Ref2VA and Turbo weights.
- [x] 1.2 Generate the native reference workflow with an optional Turbo path.
- [x] 1.3 Document the workflow inputs and verify the generated graph and profile.

## 2. Reference-conditioned shot sequence

- [x] 2.1 Generate the two-reference sequence workflow and App.
- [x] 2.2 Verify two-shot execution and the resulting audiovisual file on the existing instance.

Live render `73f5aa99-3d70-4b35-9fc9-586a3c07907b` used front and side views of the same plush, two prompts, and the installed eight-step 10Eros checkpoint. The resulting 384×256 MP4 decoded to 78 frames at 24 fps with 32 kHz stereo AAC. The plush and setting persisted at the shot boundary.

## Archive review

MiniMaxH3ReferenceToVideo routes two ordered references and switches between
LoRA and full settings. The sequence App chains clips (d0d472fa4).
