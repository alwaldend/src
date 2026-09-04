## 1. Animate the climb

- [x] 1.1 Test planted boots and the slower roll against the previous shot.
- [x] 1.2 Verify the approved scene, terrain contact, weather and loop closure.
- [x] 1.3 Check the pinned Blender download and update the scene regression test.
- [x] 1.4 Build the still, loop and complete film locally with HyperFrames.
- [x] 1.5 Verify frame timing and sound, then check the episode instructions.

## Verification

The previous shot failed the boot lift check at frame 13. The approved
scene advances 3.525 m along the glacier and gains 0.843 m in height.
Across 1,441 poses, planted boots moved less than 0.001 mm while
supporting the push. At least one mitten stayed within 1 mm of the
stone. The sleeves cleared the stone and skirt in 2,882 checks.

The packed scene and recording matched their bucket downloads byte
for byte. A single conditional upload of the scene succeeded after the
multipart request failed. The still and videos remain local.

Blender 5.3.1 rendered frame 1092 again from the download. The video
build reused the 1,440 verified Cycles frames from that scene. HyperFrames
rendered a 24-second silent loop with no adjacent duplicate frames.
The still matches its frame 1092. The film contains 24 repeats of the
encoded frames. All 34,560 timestamps are within half a millisecond
of their targets. The decoded stereo track matches the source across
27,456,647 samples per channel. The test rejected a 120-frame extract.
