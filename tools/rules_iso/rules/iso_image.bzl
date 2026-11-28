"""Build an ISO image from declared files in the repository workspace."""

def _iso_image_impl(ctx):
    by_name = {}
    for target, name in ctx.attr.files.items():
        files = target.files.to_list()
        if len(files) != 1:
            fail("%s must provide exactly one file" % target.label)
        if name in by_name:
            fail("Duplicate ISO file name: %s" % name)
        by_name[name] = files[0]

    args = ctx.actions.args()
    args.add("--")
    args.add(ctx.outputs.out)
    args.add(ctx.attr.volume_id)
    for name in sorted(by_name):
        args.add_all([name, by_name[name].path])

    ctx.actions.run(
        executable = ctx.attr._writer[DefaultInfo].files_to_run,
        arguments = [args],
        inputs = by_name.values(),
        outputs = [ctx.outputs.out],
        env = {"TZ": "UTC"},
        mnemonic = "IsoImage",
    )

iso_image = rule(
    implementation = _iso_image_impl,
    doc = "Build a deterministic ISO with named files at its root.",
    attrs = {
        "files": attr.label_keyed_string_dict(
            allow_empty = False,
            allow_files = True,
            mandatory = True,
            doc = "Map each input file label to its name at the ISO root.",
        ),
        "out": attr.output(mandatory = True, doc = "Output ISO image."),
        "volume_id": attr.string(mandatory = True, doc = "ISO volume identifier."),
        "_writer": attr.label(
            default = Label("//tools/rules_iso/cmd/iso_image"),
            cfg = "exec",
            executable = True,
        ),
    },
)
