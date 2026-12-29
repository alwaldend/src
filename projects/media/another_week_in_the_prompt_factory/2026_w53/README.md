---
title: Another Week in the Prompt Factory · 2026 W53 · Sisyphus
description: Reimu pushes a boulder up a glacier beneath a ring of ice
---

**December 28, 2026**

## Highpass · Circuit

Reimu braces one boot in the snow and leans into the boulder.
The camera stays behind her red bow as wind sweeps loose snow
across the pass. Above the peaks, the glacier curves back overhead
and a black hole bends a band of light around its shadow.

### Build the film, loop and still

With [repository bucket access](../../../../tools/rclone/README.md#read-from-the-repository-bucket),
run the following from the repository root. Installations need local
FFmpeg with libvpx-vp9 and ffprobe. Bazel provides Blender, HyperFrames
and Chrome.

```sh
week=projects/media/another_week_in_the_prompt_factory/2026_w53
bazel build "//$week:render" "//$week:loop" "//$week:still"
bazel test "//$week:render_test"
```

Find the outputs in `bazel-bin/$week/`.

| Target    | File                               | Contents                                           |
| --------- | ---------------------------------- | -------------------------------------------------- |
| `:render` | `Highpass-Rite-of-Ascendancy.webm` | Full 9:32 film with the original stereo Opus track |
| `:loop`   | `Highpass-Circuit.webm`            | Silent 24-second cycle at 60 fps                   |
| `:still`  | `Highpass-Circuit.png`             | Frame 1092 of the cycle                            |

The first build renders 1,440 frames in Cycles. Even the still uses
the finished loop. Keep the lossless intermediate `circuit.webm` if
you plan to edit the [HyperFrames](../../../../tools/hyperframes/README.md)
composition in `index.html`. To reuse it after a cache clean, copy it
to `$week/out/saved.webm` and add `"--//$week:source=//$week:saved"`
to the build and test commands. Omit the override after editing the
Blender scene.

HyperFrames renders one cycle at 1280 × 720. FFmpeg extracts the still
and repeats the encoded picture 24 times. The full film plays those
34,560 frames at about 60.418 fps to match the recording. The test
compares every video packet and presentation time, the still pixels
and the decoded audio. The bucket holds the inputs. The build writes
the videos and still locally.

### Edit the climb

To fetch the packed scene without rendering, run
`bazel build "//$week:circuit"`. Copy
`bazel-bin/$week/Highpass-Circuit.blend` into a working directory.
Open it with automatic scripts disabled. Press **F12** for one frame
from the `Approach` camera or play frames 1–1440 at 60 fps.

Reimu takes 64 steps as the boulder turns three times. Scrub frames
1–46 to see one complete stride. The `Ascent` control carries the
camera, plush and stone 3.53 m forward and 0.84 m up over the fixed
`Snowfield`. Frame 1441 matches the opening pose one repeat uphill.
Leave it outside the loop.

The file includes its own `Reimu • Plush` collection. Select
`ReimuFumoRig` in the Outliner and enable overlays to adjust the push
in Pose Mode. Retime the rig, shape keys, `Stone` and `Ascent` together.
Keep the planted boot on the same patch of snow as the other foot
swings. One mitten can lift briefly while the other braces the stone.

For the original rig, four actions and fan-work credits, see
[Reimu Fumo](https://forgejo.alwaldend.com/alwaldend/src/src/branch/master/projects/media/reimu_fumo/README.md).

## Soundtrack

The episode uses _Rite Of Ascendancy_ by ΔH, Gardens, Glasse, Musature,
Myntian and Sad Keyboard Guy. The full stereo recording is a separate
48 kHz Opus file. The Blender scenes are silent.

The `:bucket_assets` target includes the recording. To fetch just the music,
run the following from the repository root.

```sh
week=projects/media/another_week_in_the_prompt_factory/2026_w53
bazel build "//$week:soundtrack.opus"
```

Copy `bazel-bin/$week/soundtrack.opus` into your editing workspace.
The film starts at the beginning of the recording and uses it once.

## Earlier studies

Afterglow and Eventide share an eight-degree marble causeway.
The offset light in the sphere's shell makes the rotation visible.
Both scenes leave the downhill side open for a character.

### Afterglow

![The sphere on a slender marble causeway above a neon city](Afterglow.png)

### Eventide

![The same ascent against a striped sunset, mountain silhouettes and a luminous grid](Eventide.png)

### Edit the studies

| Scene     | Blender file      | Scene target | Still target         |
| --------- | ----------------- | ------------ | -------------------- |
| Afterglow | `Afterglow.blend` | `:afterglow` | `:afterglow_preview` |
| Eventide  | `Eventide.blend`  | `:eventide`  | `:eventide_preview`  |

Play frames 1–72 at 24 fps. The sphere climbs 116 mm by frame 24,
slips back 58 mm by frame 33 and reaches 205 mm from its starting
point at frame 49. It rolls back, overshoots by 8 mm and settles.
Frame 73 repeats the opening pose outside the playback range.

Select `Sisyphus · burden` and open the Action Editor to adjust the
timing. Move the location and rotation keys together to keep the
sphere rolling on its 19 cm radius. Edit the slabs and trim in
`Skyway · suspended marble`. The distant scenery has its own collection.

Use `Ascent · skyline` to render the full 1920 × 1080 view in Cycles.
Append the scene into a new file to retain the camera, lighting,
compositing and timing together.

## Fetch and check the whole episode

Fetch the three scenes, both study stills and the full recording. The Blender
tests check the glacier climb and both causeway loops.

```sh
week=projects/media/another_week_in_the_prompt_factory/2026_w53
bazel build "//$week:bucket_assets"
bazel test "//$week:all"
```
