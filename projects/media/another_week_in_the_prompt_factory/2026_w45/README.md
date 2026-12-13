# Console screen

A dancer appears inside a cyan oval on the left monitor of an animated synthesizer console. The oval follows the perspective of the screen and leaves the original moving grid visible around the dancer. The console repeats every 28 frames and the dancer repeats every 270 frames. Both run at 25 fps across the 140.08-second composition.

## Source media

The composition uses three local inputs from the original edit.

| Input                  | Source                                                                  | SHA-256                                                            |
| ---------------------- | ----------------------------------------------------------------------- | ------------------------------------------------------------------ |
| 540 × 300 console loop | [neomechanica](https://video.twimg.com/tweet_video/HV7p7k2XkAAV7Bm.mp4) | `6ff9b35ebe64941cc00ade6af329a990910023ad0c124986e11ceb1cd65addfc` |
| 420 × 450 dance loop   | [Nitya_Nil](https://video.twimg.com/tweet_video/HV0ZogkWAAExhds.mp4)    | `8130d35f3cee5e79a7f127de8053e6acba4e6835569b3a5344de025bfa48f046` |
| Soundtrack             | LucaProject, “Nidhoggr”, original Opus attachment                       | `d38eac854c4098fa03f7a76cc9304aa42b2e90cea47b3b43ac1479fa42f52657` |

## Render

Supply the two source loops and the soundtrack in this week's ignored
`out/` directory. From the repository root, link the original files once
and build the composition.

```sh
week=projects/media/another_week_in_the_prompt_factory/2026_w45
mkdir -p "$week/out"
ln -s /path/to/console.mp4 "$week/out/console.mp4"
ln -s /path/to/dancer.mp4 "$week/out/dancer.mp4"
ln -s /path/to/nidhoggr.opus "$week/out/nidhoggr.opus"
bazel build "//$week:render"
```

The two [FFmpeg](../../../../tools/ffmpeg/README.md) targets decode the loops
into independent frame sheets. Use an FFmpeg build with an H.264 decoder.
If needed, select it with `--action_env=PATH=/path/to/ffmpeg/bin:/usr/bin:/bin`.

HyperFrames animates the two layers and mixes the soundtrack in the sandbox.
The result is `bazel-bin/projects/media/another_week_in_the_prompt_factory/2026_w45/console.webm`.
