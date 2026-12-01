"""Generate declared JSON outputs with the pinned Jsonnet compiler."""

def _jsonnet_to_json_impl(ctx):
    outputs = ctx.outputs.outs
    if outputs:
        directory = ctx.bin_dir.path + "/" + ctx.label.package
    else:
        catalog = ctx.actions.declare_directory(ctx.label.name)
        directory = catalog.path
        outputs = [catalog]
    args = ctx.actions.args()
    args.add("--create-output-dirs")
    args.add("--multi", directory)
    args.add(ctx.file.src.path)
    ctx.actions.run(
        executable = ctx.executable._compiler,
        arguments = [args],
        inputs = depset([ctx.file.src] + ctx.files.deps),
        outputs = outputs,
        tools = [ctx.attr._compiler[DefaultInfo].files_to_run],
        mnemonic = "JsonnetToJson",
        progress_message = "Generating JSON from %{label}",
    )
    return [DefaultInfo(files = depset(outputs))]

jsonnet_to_json = rule(
    implementation = _jsonnet_to_json_impl,
    doc = "Compile a Jsonnet object to named outputs or one directory.",
    attrs = {
        "src": attr.label(allow_single_file = [".jsonnet"], mandatory = True),
        "deps": attr.label_list(allow_files = True, doc = "All imported Jsonnet and data files."),
        "outs": attr.output_list(doc = "Named outputs. Omit to emit one directory named for this target."),
        "_compiler": attr.label(
            default = "//third_party/com_github_google_go_jsonnet:jsonnet",
            executable = True,
            cfg = "exec",
        ),
    },
)
