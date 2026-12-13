"""Sandboxed video builds for HyperFrames compositions."""

def _render_impl(ctx):
    src = ctx.file.src
    if src.basename != "index.html":
        fail("src must be the project's index.html")
    out = ctx.outputs.out
    if out.extension not in ["webm", "mp4"]:
        fail("out must end in .webm or .mp4")

    # Source and generated files have different execution roots.
    prefix = src.short_path.removesuffix(src.basename)
    inputs = [src] + ctx.files.assets
    options = ["--quiet", "--format", out.extension, "--fps", ctx.attr.fps]
    if ctx.file.composition:
        inputs.append(ctx.file.composition)
        options.extend(["--composition", ctx.file.composition.short_path.removeprefix(prefix)])
    if ctx.attr.variables:
        options.extend(["--variables", json.encode(ctx.attr.variables)])

    args = ctx.actions.args()
    args.add(ctx.executable._cli)
    args.add(ctx.executable._browser)
    args.add(out)
    args.add(json.encode(options))
    for item in inputs:
        relative = item.short_path.removeprefix(prefix)
        if item.is_directory or not item.short_path.startswith(prefix) or relative.startswith("../"):
            fail("Expected a file under %s, got %s" % (prefix, item.short_path))
        args.add(item)
        args.add(relative)
    ctx.actions.run(
        executable = ctx.executable._render,
        arguments = [args],
        inputs = inputs,
        outputs = [out],
        tools = [
            ctx.attr._cli[DefaultInfo].files_to_run,
            ctx.attr._browser[DefaultInfo].files_to_run,
        ],
        env = {
            "BAZEL_BINDIR": ctx.bin_dir.path,
            "JS_BINARY__NO_CD_BINDIR": "1",
            "PATH": "/usr/bin:/bin",
        },
        # The local FFmpeg installation supplies encoders.
        execution_requirements = {"no-remote": "1"},
        mnemonic = "HyperframesRender",
        progress_message = "Rendering HyperFrames video %{label}",
    )
    return [DefaultInfo(files = depset([out]))]

hyperframes_render = rule(
    implementation = _render_impl,
    doc = "Render an HTML composition and its declared relative assets to a video.",
    attrs = {
        "src": attr.label(allow_single_file = [".html"], mandatory = True),
        "assets": attr.label_list(allow_files = True),
        "composition": attr.label(allow_single_file = [".html"]),
        "fps": attr.string(default = "30"),
        "out": attr.output(mandatory = True),
        "variables": attr.string_dict(),
        "_browser": attr.label(default = "@com_google_chrome_headless_shell//:chrome_headless_shell_binary", executable = True, cfg = "exec"),
        "_cli": attr.label(default = "//tools/hyperframes", executable = True, cfg = "exec"),
        "_render": attr.label(default = "//tools/hyperframes/cmd/render", executable = True, cfg = "exec"),
    },
)
