"""Package a guest executable as a Nanos QCOW2 disk."""

def _ops_image_impl(ctx):
    inputs = [ctx.executable.binary, ctx.file.config, ctx.file._nanos, ctx.file._common]
    outputs = [ctx.outputs.out, ctx.outputs.checksum]
    args = ctx.actions.args()
    args.add(ctx.executable._ops)
    args.add_all(inputs)
    args.add(ctx.outputs.out)
    ctx.actions.run(
        executable = ctx.attr._builder[DefaultInfo].files_to_run,
        arguments = [args],
        inputs = inputs,
        tools = [ctx.attr._ops[DefaultInfo].files_to_run],
        outputs = outputs,
        # The local sandbox supplies qemu-img.
        execution_requirements = {"block-network": "1", "no-remote": "1"},
        mnemonic = "OpsImage",
        progress_message = "Packaging Nanos guest %{label}",
    )
    return [DefaultInfo(files = depset(outputs))]

_ops_image = rule(
    implementation = _ops_image_impl,
    attrs = {
        "binary": attr.label(cfg = "target", executable = True, mandatory = True),
        "config": attr.label(allow_single_file = [".json"], mandatory = True),
        "out": attr.output(mandatory = True),
        "checksum": attr.output(mandatory = True),
        "_builder": attr.label(
            default = Label("//tools/ops:builder"),
            cfg = "exec",
            executable = True,
        ),
        "_ops": attr.label(
            default = Label("//tools/ops"),
            cfg = "exec",
            executable = True,
        ),
        "_nanos": attr.label(
            default = Label("//third_party/com_nanovms_ops:nanos"),
            allow_single_file = True,
        ),
        "_common": attr.label(
            default = Label("//third_party/com_nanovms_ops:common"),
            allow_single_file = True,
        ),
    },
)

def ops_image(name, binary, config, out = None, **kwargs):
    """Build a QCOW2 disk and its sibling SHA-256 file in an offline sandbox.

    Args:
        name: Bazel target name.
        binary: Guest executable for Linux amd64.
        config: OPS JSON profile.
        out: Disk filename, defaulting to <name>.qcow2.
        **kwargs: Common Bazel target attributes.
    """
    out = out or name + ".qcow2"
    _ops_image(
        name = name,
        binary = binary,
        config = config,
        out = out,
        checksum = out + ".sha256",
        **kwargs
    )
