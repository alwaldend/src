# Another Eden · Aerial Dance

Pippa flies across a CRT in a turquoise desk scene. Four animation drawings by Napixelz alternate over fourteen flight figures. The 140 BPM score uses percussion strengths measured from _Another Eden_ by Lax1u57. Each phrase lands on a beat, with occasional passes that wrap across the glass. The animation lasts 404.0135 seconds. The room illustration carries the Omorphia credit.

Both the desk and wide cameras stay fixed for the entire arrangement.

Build either camera view from the repository root.

```sh
bazel build //projects/media/another_week_in_the_prompt_factory/2026_w49:desk
bazel build //projects/media/another_week_in_the_prompt_factory/2026_w49:wide
```

Bazel writes `desk.webm` and `wide.webm` under `bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w49/`.

For a standalone CLI render, stage the inputs under `out/` to keep local history outside the source directory.

```sh
stage="$PWD/out/another_eden_flight/composition"
mkdir -p "$stage"
bazel build //projects/media/another_week_in_the_prompt_factory/2026_w49:bucket_assets
cp -R bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w49/assets "$stage/"
cp -R projects/media/another_week_in_the_prompt_factory/2026_w49/{index.html,assets,flight.js} "$stage/"
output="$PWD/out/another_eden_flight"
bazel run //tools/hyperframes -- render "$stage" --fps 60 --format webm \
    --variables '{"camera":"desk"}' --output "$output/desk.webm"
```

The visual render is silent. Set `SOUNDTRACK` to the original Opus recording and run the following command to restore the audio from its first sample.

```sh
ffmpeg -i "$output/desk.webm" -i "$SOUNDTRACK" -map 0:v:0 -map 1:a:0 \
    -c copy -shortest "$output/another_eden.webm"
```

Edit the figure library and phrase sequence in `flight.js`. The two camera crops, CRT perspective projection and drawing pass are in `index.html`.
