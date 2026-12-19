# Audio-driven control room

Twenty-six CRT instruments respond to _Irreversibilia_ by Ankurage while Pippa works at the center console. The scene runs for 3,409 frames at 24 fps and 1920 × 1492. Each seek recomputes the display state from the stereo recording. Oscilloscopes use waveform samples, and the other instruments respond to frequency bands, energy or transients. The 158-frame operator sprite sequence runs forward and backward.

`displays.js` contains the signal analysis, instrument drawing and glass projection. `registration/panels.json` describes each instrument. The corresponding homographies and compressed RGBA mask register the instruments to the CRT faces. The mask’s blue channel identifies the display and alpha records its coverage.

The restored background combines the photograph’s original wall with the ImageGen reconstruction of the unstaffed consoles. A second plate carries the cleaned CRT glass. The operator atlas holds a matted MiniMax keypad performance from an ImageGen keyframe. Its 192 × 120 cells isolate the operator and console. The earlier Blender pose used the [Darlin Pippa model](../../../../third_party/ai_darlin_pippa/README.md).

## Render with the recording

Use the original _Artcore-Ankurage-Irreversibilia-不-可-逆-な-現-実.opus_ attachment. From the repository root, set `SOUNDTRACK` to its path. FFmpeg derives both the stereo analysis samples and the playback track from that recording. The picture, registration and editable instruments are included here. Rendering requires WebGL 2 in Chromium.

```sh
SCENE="$PWD/out/control-room"
mkdir -p "$SCENE"
bazel build //projects/media/another_week_in_the_prompt_factory:week48_assets
cp -r projects/media/another_week_in_the_prompt_factory/2026_w48/{index.html,displays.js,registration} "$SCENE/"
cp -r bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w48/{registration,assets} "$SCENE/"
ffmpeg -v error -i "$SOUNDTRACK" -ac 2 -ar 12000 -f s16le "$SCENE/assets/stereo-analysis.pcm"
ffmpeg -v error -i "$SOUNDTRACK" -c:a aac -b:a 256k "$SCENE/assets/soundtrack.m4a"
bazel run //tools/hyperframes -- render "$SCENE" --output "$PWD/out/control-room.mp4"
```
