## 1. Stage and performance

- [x] 1.1 Inspect source coverage, music timing, cuts and choreography.
- [x] 1.2 Build a distinct stage, costumes and camera blocking.
- [x] 1.3 Animate the dance, inspect contacts and verify the saved scene.

## 2. Export

- [x] 2.1 Render and sync the film with the complete supplied track.
- [x] 2.2 Verify playback, scene checks and project documentation.
- [x] 2.3 Source the IBM stories and check the timed captions in the final edit.

## Verification

The source has 2,085 frames. The replacement recording runs 87.0335 s.
Retimed the movement phrases at 24 fps and matched the cuts to the
102 BPM track. Checked contact poses on the deformed meshes, then
reviewed the footwork, duets, deck, overhead shot and floor finale.

The first full rehearsal caught a ceiling baffle in the overhead shot.
Lowering the camera and widening the lens cleared the sightline. The
frame 960 regression test failed before the change and passed afterward.
The packaged scene test also verified the performers and their colors,
the shoe and hand movement, and the absence of external files.

Verified all 2,089 rendered frames by checksum. Both local MP4s played
and passed seek checks at 1280 × 720. Decoding the AAC track yielded
4,177,608 stereo sample frames at 48 kHz, matching the source duration
with a correlation above 0.999. Reviewed all 21 captions in the encoded
cut. The scene and poster matched their bucket downloads byte for byte.
