# Another Week in the Prompt Factory · 2026 W51

The December 14 project starts with a blank 1920 × 1080 frame at 24 fps.
Add visual layers in [index.html](index.html). The soundtrack, _re:con[figurar]_
by Na'o & Ascellia 澪, starts at zero and runs for 282.0135 seconds.
The composition rounds up to the next whole frame.

The [original Opus recording](assets/soundtrack.opus) is included in Git LFS.
Fetch it and render the composition from the repository root.

```sh
week=projects/media/another_week_in_the_prompt_factory/2026_w51
git lfs pull --include="$week/assets/soundtrack.opus"
bazel build "//$week:render"
```

The render is written to `bazel-bin/$week/week51.webm`.
