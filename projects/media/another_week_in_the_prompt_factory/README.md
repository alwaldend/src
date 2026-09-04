# Another Week in the Prompt Factory

Each episode is dated by the Monday of its ISO week in Moscow time.
Open an episode for its source, credits and rendering commands.

| ISO week                | Monday      | What to supply locally                                                       |
| ----------------------- | ----------- | ---------------------------------------------------------------------------- |
| [`2026_w45`](2026_w45/) | November 2  | Two animation loops and the recording of _Nidhoggr_                          |
| [`2026_w46`](2026_w46/) | November 9  | Seventeen clips, the CRT background and _Between Life and Death_             |
| [`2026_w47`](2026_w47/) | November 16 | The monochrome painting and _Halcrya_                                        |
| [`2026_w48`](2026_w48/) | November 23 | _Irreversibilia_ drives the 26 CRT displays                                  |
| [`2026_w49`](2026_w49/) | November 30 | Both camera views render silently. Add _Another Eden_ for sound.             |
| [`2026_w50`](2026_w50/) | December 7  | Both the short and album cuts render silently. Add _Baryogenesis_ for sound. |
| [`2026_w51`](2026_w51/) | December 14 | The Blender synth performance and _re:con[figurar]_ use the bucket.          |
| [`2026_w52`](2026_w52/) | December 21 | _Sunrise_ includes the Blender scene, movie, city image and music cut.       |
| [`2026_w53`](2026_w53/) | December 28 | _Highpass · Circuit_ builds from the bucket scene and recording.             |

Bazel fetches uncached binary layers through [rclone](../../../tools/rclone/README.md).
Run the episode commands from the
repository root. Weeks 45–50 use [HyperFrames](../../../tools/hyperframes/README.md).
Weeks 51 and 52 use Blender and FFmpeg. Week 53 uses Blender, HyperFrames and FFmpeg.
