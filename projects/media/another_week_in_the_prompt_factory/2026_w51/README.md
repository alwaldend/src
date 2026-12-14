# Another Week in the Prompt Factory · 2026 W51

The [Blender file](synth.blend) opens on **Blue Terrace**. The maid plays
a 49-key synthesizer in sunlight on the nearest block at the lower left.
Render the **Terrace** camera in Cycles. Collection 15 projects the packed
reference photograph onto the terraces, wall and pipework. Keep
**Reference • projection origin** fixed when editing the shots. The blue
horizon extends the water beyond the edges of the photograph.

The timeline markers name the shots and musical cues. In collection 10,
move **Camera • pivot** to aim the shot. Rotate it around Z to circle the
performer or around X to change the elevation. On **Terrace**, use local
Z to move closer or farther away and rotate around local Z to roll the
camera. Adjust focal length, shift and focus distance in Camera Data
Properties. The last key before each cut uses constant interpolation.

In collection 10, **Noon • single sun** lights the performer, synthesizer
and concrete. Rotate it to change the highlights and the direction of
the moving shadow. The compositor adds blue skylight and softens the edges.

For a transparent close-up, switch to **Low Tide | 195 BPM** and render
the **Performance** camera. Both scenes share the same animation. To see
the embroidered apron and tail in full, hide collections 07 and 08 in the
viewport and, in Blue Terrace, collection 14 for the stand. The hands stay
in the playing pose.

In collection 01, rotate **Torso** to lean from the waist. **Neck turn**
adds nods and glances relative to the chest. The two **Shoulder** controls
carry the upper sleeves and elbows. Each forearm tracks its **Wrist**
target, keeping the fingers on their original keys during the sway.
The **Loose hair** objects in collection 03 have separate keys for the
delayed swing of the curls.

Select **Head** in collection 01. Under **Object Properties → Custom
Properties**, key **Gaze** to follow the keyboard. **Focus** lowers the
upper lids, angles the brows and purses the lips. **Smile** lifts the
cheeks, lower lids and brows as the mouth opens. **Blink** closes the
eyelids over the recessed eyes. The **Smile seal** and **Focus seal**
shape keys on **Face** keep the lids together during a blink. The head
controls drive both keys automatically.

Compare frames 1, 520, 2130 and 3850 in Cycles to see the changes in
expression. Solid shading omits the eye paint and ink outlines.

In the Shader Editor, select **Forelock** to adjust **Sheen** and
**Strands** in **Hair • brushed silk**. Select **Cornea** for **Fibres**
in **Eyes • radial wash**, or **Sleeve** for **Sheen** in **Cloth • velvet
edge**. Each control affects all objects sharing that material.

Each hand is a continuous mesh. In collection 09, the **Joint** and **Tip**
controls bend the fingers and place the pads on the keys.

Frames 1–7,333 cover [the original recording](assets/soundtrack.opus)
of _re:con[figurar]_ by Na'o & Ascellia 澪 at 26 fps. Timeline markers
identify the musical phrases. The playing follows the rhythm and dynamics
of the recording and uses a simplified set of pitches. The main beat spans
eight frames at 195 BPM. The triplet passage near 1:21 slows to about 182 BPM.
After a pause, the hands pick up the faster beat at 1:46.

The finished video opens on the wide view of all four terraces. FFmpeg
holds Blender frame 578 for 33 frames (1.27 seconds), then cuts to the
moving shadow at frame 34. The raw Blender timeline still starts on the
shadow and reaches the wide view at frame 578.

After the quiet passage the camera tracks along the keys at frame 2791.
Compare the overhead at frame 5319 with the low arc at 5351. The camera
rises over the performer at frame 6631 and returns to the wide view as
the last notes fade.

Fetch both Git LFS files from the repository root. To check a single frame
before rendering the whole song, run the pinned Blender in the background.

```sh
week=projects/media/another_week_in_the_prompt_factory/2026_w51
git lfs pull --include="$week/synth.blend,$week/assets/soundtrack.opus"
bazel run //third_party/org_blender_blender:blender -- \
  --background --factory-startup --disable-autoexec "$PWD/$week/synth.blend" \
  --render-output "$PWD/out/week51/frame-####" --render-frame 5351
```

For the full video, the build also needs local FFmpeg with libvpx-vp9.

```sh
bazel build "//$week:render"
```

Under `bazel-bin/$week/`, `week51.webm` contains the 1920 × 1080 performance
with the complete Opus stream copied into the video. Build
`//$week:performance.webm` for the silent cut or `//$week:frames` for the
original PNGs.

For the 1280 × 720 upload copy, use FFmpeg with libx264 and AAC enabled.
This target converts the finished WebM to `bazel-bin/$week/week51.mp4`
and keeps the same opening, frame rate and duration.

```sh
bazel build "//$week:mp4"
```
