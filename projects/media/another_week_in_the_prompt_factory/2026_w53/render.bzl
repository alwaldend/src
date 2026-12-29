"""Build the lossless animation input and fit the rendered cycle to the recording."""

def _ffmpeg(ctx, inputs, args):
    out = ctx.outputs.out
    ctx.actions.run(
        executable = "ffmpeg",
        inputs = inputs,
        outputs = [out],
        arguments = ["-nostdin", "-v", "error", "-y"] + args + [out.path],
        use_default_shell_env = True,
        execution_requirements = {"no-remote": "1"},
        mnemonic = "Week53Video",
        progress_message = "Writing " + out.short_path,
    )

def _plate_impl(ctx):
    frames = ctx.file.src
    if not frames.is_directory:
        # A previously rendered plate can stand in for the Cycles render.
        ctx.actions.symlink(output = ctx.outputs.out, target_file = frames)
        return
    _ffmpeg(ctx, [frames], [
        "-framerate",
        "60",
        "-start_number",
        "1",
        "-i",
        frames.path + "/%04d.png",
        "-frames:v",
        "1440",
        "-vf",
        "format=gbrp",
        "-c:v",
        "libvpx-vp9",
        "-lossless",
        "1",
        "-row-mt",
        "1",
        "-tile-columns",
        "2",
        "-cpu-used",
        "6",
        "-g",
        "60",
        "-an",
    ])

week53_plate = rule(
    implementation = _plate_impl,
    attrs = {
        "src": attr.label(allow_single_file = True, mandatory = True),
        "out": attr.output(mandatory = True),
    },
)

def _film_impl(ctx):
    loop = ctx.file.loop
    song = ctx.file.song

    # Give each frame one tick at a rate of 24 cycles per recording.
    # The original has 27,456,647 decoded samples per channel at 48 kHz.
    cycles = 24
    rate = "%d/27456647" % (cycles * 1440 * 48000)
    _ffmpeg(ctx, [loop, song], [
        "-stream_loop",
        str(cycles - 1),
        "-i",
        loop.path,
        "-i",
        song.path,
        "-map",
        "0:v:0",
        "-map",
        "1:a:0",
        "-c",
        "copy",
        "-r:v",
        rate,
        "-bsf:v",
        "setts=ts=N:duration=1",
    ])

week53_film = rule(
    implementation = _film_impl,
    attrs = {
        "loop": attr.label(allow_single_file = [".webm"], mandatory = True),
        "song": attr.label(allow_single_file = [".opus"], mandatory = True),
        "out": attr.output(mandatory = True),
    },
)
