# Seated plush dance

A hat-wearing plush rocks on a stone ledge inside a dim chamber. This HyperFrames recreation uses two layers cut from the production's source photograph. The editable sway pivots around the seated figure's base. The original MiniMax H3 render also deformed the fabric and paws.

The short cut runs four cycles in 15.193107 seconds at 768 × 1024. The album cut runs 61 cycles in 256.013420 seconds. The original edits repeat a 104-frame cycle at different speeds, with 416 frames in the short cut (about 27.38 fps) and 6,344 in the album cut (about 24.78 fps). HyperFrames samples the reconstructed sway at 24 fps. Both entry points share their assets and choreography.

Build either cut from the repository root.

```sh
bazel build //projects/media/another_week_in_the_prompt_factory/2026_w50:short
bazel build //projects/media/another_week_in_the_prompt_factory/2026_w50:album
```

Bazel writes `short.webm` and `album.webm` under `bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w50/`.

For a standalone CLI render, stage the inputs under `out/` to keep local history outside the source directory.

```sh
stage="$PWD/out/seated_plush/composition"
mkdir -p "$stage"
bazel build //projects/media/another_week_in_the_prompt_factory/2026_w50:bucket_assets
cp -R bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w50/assets "$stage/"
cp -R projects/media/another_week_in_the_prompt_factory/2026_w50/{index.html,dance.css,compositions} "$stage/"
bazel run //tools/hyperframes -- render "$stage" --fps 24 --format webm --output "$PWD/out/seated_plush/short.webm"
bazel run //tools/hyperframes -- render "$stage" --composition compositions/album.html --fps 24 --format webm --output "$PWD/out/seated_plush/full.webm"
```

Both compositions render silently. To restore the score using a local copy of celtix’s _Baryogenesis_, set `recording` to its path. The short edit uses 15.193107 seconds starting at 03:20.00. The album edit starts at 00:00 and runs for 256.013420 seconds.

```sh
recording="/path/to/celtix-Baryogenesis.opus"
ffmpeg -i out/seated_plush/short.webm -ss 00:03:20.00 -i "$recording" \
  -map 0:v:0 -map 1:a:0 -c:v copy -c:a libopus -t 15.193107 out/seated_plush/short-with-score.webm
ffmpeg -i out/seated_plush/full.webm -i "$recording" \
  -map 0:v:0 -map 1:a:0 -c:v copy -c:a libopus -t 256.013420 out/seated_plush/full-with-score.webm
```
