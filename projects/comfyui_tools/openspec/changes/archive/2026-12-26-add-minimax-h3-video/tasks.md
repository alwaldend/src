## 1. Workflow generation

- [x] 1.1 Generate and verify both native workflow graphs, including the model
      selections, audio path, and first/last-frame links.

## 2. Chained prompt sequence

- [x] 2.1 Package the native loop graph and App with multiline input and shared clip settings.
- [x] 2.2 Verify a chained render on the existing endpoint and inspect its video and audio streams.

Live smoke test (2026-12-03): two sailboat prompts separated by a blank line, 39 frames per shot, 384×256, seed 42. The endpoint provided an eight-step 10Eros H3 denoiser. Job `f0dc9d40-e079-4792-ad4a-f23b61e9cb3b` produced 78 decoded H.264 frames at 24 fps and 32 kHz stereo AAC. The sailboat and horizon carry across frames 39 and 40, and the dock appears in the second shot.

## Archive review

H3 text, first/last frame and prompt sequence graphs and Apps produce H.264
MP4 with generated audio (b2ba31591).
