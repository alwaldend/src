## 1. Performance

- [x] 1.1 Reproduce discontinuities in the first performance.
- [x] 1.2 Rework movement and check the revised choreography in motion.
- [x] 1.3 Introduce Bobfuscation and end with the Java servlet rumour.
- [x] 1.4 Render the captioned edit and verify the full performance and assets.
- [x] 1.5 Verify independent HyperFrames caption rendering from the SRT.

## Verification

The original shot at frame 869 moved a dancer’s pelvis 71 cm in one
24 fps frame. Checking each side of a cut separately means a camera change
cannot hide a jump within a turn. In the revised edit the largest pelvis
step over the same time interval was 23 cm. The motion checks cover the opening,
the hand plant, the landing between flips and the roll into the backspin.

Moving to 48 fps exposed a separate lighting defect. The machine room
ran through all its pulses in half the song. The test now compares a
lamp’s peak and trough on the first and last full measures.

The character, scene and three stills matched the repository downloads.
The 4,178 HyperFrames overlays agree with the SRT to within one frame.
The timeline has 20 sequential cards on one track, which triggers a
density warning. Runtime, layout and motion checks passed. The first
15 cards were unchanged when the ending was revised.

Verified the checksums of all 4,178 rendered frames and inspected all 20
cards in the captioned MP4. The video plays at 48 fps with 1,280 × 720
pixels per frame. The decoded soundtrack matches the source length of
4,177,608 stereo sample frames at 48 kHz. The Java servlet rumour appears
only on the final card.
