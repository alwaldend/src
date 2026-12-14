"""Render the full week 51 performance and mux the original soundtrack."""

def _frames_impl(ctx):
    frames = ctx.actions.declare_directory(ctx.label.name)
    ctx.actions.run(
        executable = ctx.attr._blender[DefaultInfo].files_to_run,
        inputs = [ctx.file.src],
        outputs = [frames],
        arguments = [
            "--background",
            "--factory-startup",
            "--disable-autoexec",
            ctx.file.src.path,
            "--render-output",
            frames.path + "/####",
            "--render-format",
            "PNG",
            "--render-anim",
        ],
        mnemonic = "Week51Frames",
        progress_message = "Rendering the synthesizer performance",
    )
    return [DefaultInfo(files = depset([frames]))]

week51_frames = rule(
    implementation = _frames_impl,
    attrs = {
        "src": attr.label(allow_single_file = [".blend"], mandatory = True),
        "_blender": attr.label(
            default = "//third_party/org_blender_blender:blender",
            cfg = "exec",
            executable = True,
        ),
    },
)

def _ffmpeg(ctx, inputs, out, args):
    ctx.actions.run(
        executable = "ffmpeg",
        inputs = inputs,
        outputs = [out],
        arguments = ["-nostdin", "-v", "error", "-y"] + args + [out.path],
        use_default_shell_env = True,
        execution_requirements = {"no-remote": "1"},
        mnemonic = "Week51Video",
        progress_message = "Writing " + out.short_path,
    )

def _performance_impl(ctx):
    frames = ctx.file.frames
    video = ctx.outputs.video
    audio = ctx.file.audio
    fps = str(ctx.attr.fps)

    # Replace the first 33 frames with the wide shot without shifting the music.
    opening_frames = 33
    _ffmpeg(ctx, [frames], video, [
        "-framerate",
        fps,
        "-i",
        frames.path + "/0578.png",
        "-framerate",
        fps,
        "-start_number",
        str(opening_frames + 1),
        "-i",
        frames.path + "/%04d.png",
        "-filter_complex",
        "[0:v]tpad=stop_mode=clone:stop=%d[wide];[wide][1:v]concat=n=2:v=1:a=0[cut]" % (opening_frames - 1),
        "-map",
        "[cut]",
        "-c:v",
        "libvpx-vp9",
        "-pix_fmt",
        "yuv420p",
        "-b:v",
        "0",
        "-crf",
        "16",
        "-row-mt",
        "1",
        "-tile-columns",
        "2",
        "-cpu-used",
        "3",
    ])

    _ffmpeg(ctx, [video, audio], ctx.outputs.out, [
        "-i",
        video.path,
        "-i",
        audio.path,
        "-map",
        "0:v:0",
        "-map",
        "1:a:0",
        "-c",
        "copy",
    ])
    return [DefaultInfo(files = depset([ctx.outputs.out]))]

week51_performance = rule(
    implementation = _performance_impl,
    attrs = {
        "audio": attr.label(allow_single_file = [".opus"], mandatory = True),
        "fps": attr.int(mandatory = True, doc = "Frame rate of the Blender scene."),
        "frames": attr.label(allow_single_file = True, mandatory = True),
        "out": attr.output(mandatory = True),
        "video": attr.output(mandatory = True),
    },
)
