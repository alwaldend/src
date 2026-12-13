"""Convert a declared media file with the local FFmpeg installation."""

def _convert_impl(ctx):
    args = ctx.actions.args()
    args.add_all(["-nostdin", "-v", "error", "-y"])
    args.add_all(ctx.attr.input_args)
    args.add("-i", ctx.file.src)
    args.add_all(ctx.attr.output_args)
    args.add(ctx.outputs.out)
    ctx.actions.run(
        executable = "ffmpeg",
        arguments = [args],
        inputs = [ctx.file.src],
        outputs = [ctx.outputs.out],
        use_default_shell_env = True,
        execution_requirements = {"no-remote": "1"},
        mnemonic = "FFmpegConvert",
        progress_message = "Converting media %{label}",
    )
    return [DefaultInfo(files = depset([ctx.outputs.out]))]

ffmpeg_convert = rule(
    implementation = _convert_impl,
    doc = "Convert one media file to one output using ordered FFmpeg options.",
    attrs = {
        "src": attr.label(allow_single_file = True, mandatory = True),
        "input_args": attr.string_list(doc = "Options before the input, such as a seek timestamp."),
        "output_args": attr.string_list(doc = "Options after the input, such as a filter graph or codec."),
        "out": attr.output(mandatory = True),
    },
)
