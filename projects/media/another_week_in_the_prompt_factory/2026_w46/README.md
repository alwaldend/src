# Dual-screen montage

Two blue CRTs show the same 17 silent clips inside a still from _Serial Experiments Lain_. Each clip keeps its full frame and original proportions. The screen treatment adds a blue-black letterbox, reflected light and scanlines. The 14,399-frame sequence repeats under Raphiiel and RoquiRa’s _Between Life and Death_ until frame 19,411 (10:47.03 at 30 fps).

`index.html` contains the timed tracks. `screens.css` maps their rectangular rasters to the photographed screen corners. The second new clip starts at 28.7 seconds, and clip 3 uses its first 122 frames. The whole composition is 640 × 452.

## Render from local inputs

Use the source attachments listed below. The repository carries the edit and screen treatment. The clips, anime still and recording are supplied separately. From the repository root, set `MEDIA` to the directory containing the attachments with their original filenames and run the following commands. FFmpeg needs an H.264 decoder for the still and the video clips.

```sh
SCENE="$PWD/out/dual-screen-montage"
mkdir -p "$SCENE/assets"
cp projects/media/another_week_in_the_prompt_factory/2026_w46/{index.html,screens.css} "$SCENE/"
cp "$MEDIA/Raphiiel-RoquiRa-Between-Life-And-Death.opus" "$SCENE/assets/soundtrack.opus"
ffmpeg -v error -i "$MEDIA/lain-serial-experiments-lain.mp4" -an -update 1 "$SCENE/assets/background.png"
index=1
for clip in JblSm4iJQJ0_XFVj zdZPy7faoe0esZ8X jbr1X5RV6kUyUCSj RGAAKG8xu3GeamVB \
  bmULt4vrIdarZd8P RLjKZrrIkmq9TiLn otMsPnMv7OJtEDve smBE8GaudUyl8S7k yuyuko-fumo \
  f5k-SEnp1C-kA_BF zUxOJtaMta79PIYz uqHpaxOVx1QRc3X3 KObG5d9GYmbpL864 \
  giMeO2siA0XFFq4M SSKIuHBww8U9BtNq mLZ8UkMdTBTMiUPL NVcAony8cuKVJIpU
do
  cp "$MEDIA/$clip.mp4" "$SCENE/assets/clip$index.mp4" || exit 1
  index=$((index + 1))
done
bazel run //tools/hyperframes -- render "$SCENE" --output "$PWD/out/dual-screen-montage.mp4"
```
