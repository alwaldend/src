# Another Week in the Prompt Factory · 2026 W52

## Sunrise Bang Your Head Against the Wall

IBM Bob stands at the window in a blue hard hat and dark pinstripe suit,
watching the figure on the bridge. He releases his hands from behind his
back and straightens his tie. He draws back and strikes the window with
his helmet on the downbeats. Cracks, blood and clots build up on the glass.
The final blow breaks through the pane. His head stays caught in the
opening as his shoulders drop and his arms go slack.

## Sources

- **City illustration** — [Pixiv artwork 140644867](https://www.pixiv.net/artworks/140644867)
  and [Danbooru post 11048575](https://danbooru.donmai.us/posts/11048575?q=cityscape+very_wide_shot+).
- **Music** — [YouTube reference 1](https://m.youtube.com/watch?v=GfVGBeN00S4)
  and [YouTube reference 2](https://m.youtube.com/watch?v=InD4Ev5hZWE).
- **Character** — The supplied IBM Bob video, especially the black suit,
  white shirt and tie at 00:09.5. The helmet, face and earpieces are modeled
  in Blender.
- **Movement and sound** — The supplied _Dead Space Remake_ hallway clip.
  The final mix uses ten recorded strikes with quieter glass resonance
  and a separate cascade of falling glass on the last hit.

## Open the final cut

With [repository bucket access](../../../../tools/rclone/README.md#read-from-the-repository-bucket),
fetch the editable scene or watch the 1920 × 1080 movie. From the
repository root, run

```sh
project=projects/media/another_week_in_the_prompt_factory/2026_w52
bazel build "//$project:Sunrise.blend" "//$project:Sunrise.mp4"
```

Open the files under `bazel-bin/$project/`. Copy the scene to a working
directory before editing. The `:bucket_assets` target fetches all four
files pinned in [files.json](files.json).

The packed scene is the master for the finished movie. Its Video Sequencer
has two stereo tracks, music on channel 1 and effects on channel 2.
Mute channel 1 to hear the contacts and glass alone. The opening moves
from Bob’s reflection to his clasped hands at frame 49. Frame 84 starts
a continuous view of his face and tie. His right hand grips the knot
on frames 104–123 while his left arm stays down. The profile begins
at frame 156.

## Generate a working scene

The Python builder produces the earlier working scene with a two-handed
tie adjustment and individually editable sound layers. The final camera
cuts, poses, glass fragments and stereo mix are edits in the packed
master. Start from that file to revise the approved cut.

To generate a working scene from the pinned image and music, choose an
unused output path and run

```sh
project=projects/media/another_week_in_the_prompt_factory/2026_w52
output="$PWD/out/another_week_in_the_prompt_factory/2026_w52"
bazel build "//$project:city.png" "//$project:cue.wav"
assets="$PWD/bazel-bin/$project"
bazel run "//$project:window" -- "$assets/city.png" "$output/Sunrise working.blend" "$assets/cue.wav"
```

For a local build, substitute the absolute paths of the original 2000 × 1014
city PNG and the [audio cue](#audio-cue). The builder works offline with
local assets once its dependencies are cached.
Omit the cue for effects alone. These builds synthesize the collisions.

To include the recorded layers in the working scene, set `gameplay` to the absolute path of the original hallway MP4.
Keep the first 42 seconds in order so that the cuts in [foley.py](foley.py)
line up with their source.

```sh
bazel run //tools/ffmpeg -- -i "$gameplay" -map 0:a:0 -vn -t 42 \
  -ac 2 -ar 48000 -c:a pcm_s16le "$output/impacts.wav"
bazel run "//$project:window" -- "$assets/city.png" \
  "$output/Sunrise with recordings.blend" "$assets/cue.wav" "$output/impacts.wav"
```

The builder packs the image, sound effects and any supplied cue.
Neither reference video is needed for playback. Open the saved file and press
**Space** to play or **F12** to render a frame in Cycles.

The timeline runs for 779 frames at 24 fps. Each beat at 160 BPM spans
nine frames. **Impact 01** lands on frame 204, the nearest frame to the
drop at 8.475 seconds. The following hits fall one or two bars apart.
In the working scene, the rear camera moves in as Bob releases his hands. **Collar** cuts in at
frame 41. **Silk** frames the shirt and both hands from frames 55 to 109.
Bob pinches the loose knot with his right hand and smooths the blade
with his left. **Collar** returns to his face at frame 110.
**Profile** takes over at frame 141. His hands
drop and he holds still before the first strike.
From frames 305 to 477, **Through glass** looks back at Bob through the
spreading stains. The camera returns to the room for the second half.
**Breakthrough** cuts outside at frame 698. The last strike lands on
frame 708. The pane separates around the helmet on the next frame.
The helmet dents as the outer fragments peel away. The exterior camera
stays on the break, easing back to show Bob’s shoulders and hands.
His fingers uncurl as the casing catches on the lower rim. From frame
742 the camera holds still while drops fall from the broken edge.
**Window | camera** remains available for inspecting the wider room.

- In **01 | View**, move **City | artwork** to reframe the packed image.
  **Glass | 6 mm** appears as wire in Solid mode so the city stays visible.
- **02 | Window frame** holds the mullions and perimeter rails. The drapes
  and lamp are in **03 | Apartment**. **04 | Lighting** controls
  daylight and the light reflected into the room.
- Edit the **City light** shader group to adjust the indigo shadows and cyan
  highlights shared by the apartment and the observer.
- In **05 | Observer**, select **Performance** to edit the pose keys.
  The arms trail the shoulders and the shoes stay planted.
  Moving the parent **Observer** changes the distance to the pane.
  **Head** carries the shell, face, earpieces and helmet. Adjust individual
  joints on **Right fingers** and **Left fingers**. On **Tie | blade**, **Slip**
  moves the fabric with the knot and **Tension** lifts it off the shirt.
  The **Draw through collar** hook on **Tie | loop** follows the wrap.
  Edit the grip offsets in [tie.py](tie.py) when changing the lift.
- **06 | Stress lines** holds the cracks. **07 | Blood on glass** holds
  the spray, clots, drips and stains on the suit. **08 | Shattered glass**
  holds the cutter, fractured rim and flying shards. The core and rim
  fragments share cut edges at rest and have individual flight paths.
- In the working scene’s Video Sequencer, channel 1 carries the music, channel 2 the
  original glass resonance with increasing crackle and channel 3 the
  final break, recorded scrapes and falling debris. Channel 4
  adds contact and a wet release timed to each recoil. Channel 5 holds the
  opening sounds from the recording. Mute channel 4 to isolate the glass
  strikes over the music. If you retime a hit, move the corresponding
  sound strips, music volume keys, camera and glass effects with the body.

The hands use Blender Studio’s CC0
[Human Base Meshes](../../../../third_party/org_blender_demo_assets/README.md).
The builder copies the geometry into the scene so the original asset library
is only needed at build time.

To publish a revision, use the [media uploader](../../README.md#publishing-production-files)
with the same production directory and filename. Update the integrity
value in `files.json` and rebuild that file to verify the upload.

## Audio cue

The animation uses **02:21.549–02:54** of Nia Archives’ _Sunrise Bang Ur
Head Against Tha Wall (Mall Grab Headbanger Remix)_. The cut starts where
both channels are close to zero.

To prepare the cue, set `recording` to the absolute path of the full Opus
recording and run from the repository root. The WAV stays in the ignored
`out/` directory.

```sh
output="$PWD/out/another_week_in_the_prompt_factory/2026_w52"
mkdir -p "$output"
bazel run //tools/ffmpeg -- -i "$recording" -map 0:a:0 \
  -ss 00:02:21.549 -to 00:02:54 -c:a pcm_f32le "$output/cue.wav"
```
