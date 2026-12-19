# Dance on the skull

The HyperFrames composition places eight pencil-textured drawings on the skull at the base of a tree. Each drawing holds for three frames at 24 fps. The cycle starts two frames into the sequence to align the alternating step accents with the music. A contact shadow, changing paper grain and narrow static bands integrate the drawings with the painting. The four-second visual phrase repeats over the full 313.833333-second arrangement.

The thread supplied the monochrome painting and _Halcrya_ by SpiralFlip. To render with the original inputs, set `ARTWORK` to the 736 × 736 JPEG and `SOUNDTRACK` to the Opus recording. Run from the repository root.

```sh
stage="$PWD/out/skull_dance"
mkdir -p "$stage/assets"
cp projects/media/another_week_in_the_prompt_factory/2026_w47/index.html "$stage/"
bazel build //projects/media/another_week_in_the_prompt_factory:week47_assets
cp bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w47/assets/pencil_poses.png "$stage/assets/"
cp "$ARTWORK" "$stage/assets/backdrop.jpg"
bazel run //tools/hyperframes -- render "$stage" --format webm --fps 24 --output "$stage/loop.webm"
awk 'BEGIN { for (i = 0; i < 79; i++) print "file loop.webm\nduration 4" }' > "$stage/sequence.txt"
ffmpeg -f concat -i "$stage/sequence.txt" -i "$SOUNDTRACK" -map 0:v:0 -map 1:a:0 -c copy -t 313.833 "$stage/skull_dance.webm"
```
