"""Local Talos disk assembly."""

_COREUTILS = "@aspect_bazel_lib//lib:coreutils_toolchain_type"
_TAR = "@aspect_bazel_lib//lib:tar_toolchain_type"
_TALOS = Label("//tools/rules_talos/talos:toolchain_type")

def _talos_imager_toolchain_impl(ctx):
    imager = ctx.file.imager
    if not imager.is_directory:
        fail("expected an imager OCI layout directory", attr = "imager")
    return [platform_common.ToolchainInfo(imager = imager)]

talos_imager_toolchain = rule(
    implementation = _talos_imager_toolchain_impl,
    doc = "Supply the Sidero Labs imager for one execution platform.",
    attrs = {
        "imager": attr.label(
            mandatory = True,
            allow_single_file = True,
            cfg = "exec",
            doc = "Single-platform imager OCI layout for the execution platform.",
        ),
    },
)

def _talos_image_impl(ctx):
    extensions = []
    for extension in ctx.attr.extensions:
        files = extension[DefaultInfo].files.to_list()
        if len(files) != 1 or not files[0].is_directory:
            fail("expected one OCI layout directory from %s" % extension.label, attr = "extensions")
        extensions.append(files[0])

    disk = ctx.actions.declare_file(ctx.label.name + ".raw.xz")
    toolchains = ctx.exec_groups["imager"].toolchains
    imager = toolchains[_TALOS].imager
    coreutils = toolchains[_COREUTILS].coreutils_info.bin
    tar = toolchains[_TAR]
    args = ctx.actions.args()
    args.add(tar.tarinfo.binary)
    args.add(coreutils)
    args.add(imager.path)
    args.add(ctx.attr.platform)
    args.add(ctx.attr.arch)
    args.add(disk)
    args.add_all(extensions, expand_directories = False)

    ctx.actions.run(
        executable = ctx.executable._runner,
        arguments = [args],
        inputs = depset([imager, coreutils] + extensions, transitive = [tar.default.files]),
        outputs = [disk],
        exec_group = "imager",
        execution_requirements = {"block-network": "1"},
        mnemonic = "TalosImage",
        progress_message = "Assembling Talos disk %{label}",
    )
    return [DefaultInfo(files = depset([disk]))]

talos_image = rule(
    implementation = _talos_image_impl,
    doc = "Assemble an XZ-compressed raw Talos disk from local OCI layouts.",
    attrs = {
        "arch": attr.string(
            default = "amd64",
            values = ["amd64", "arm64"],
            doc = "Guest architecture. Extensions must match this architecture.",
        ),
        "extensions": attr.label_list(
            doc = "Single-platform OCI layouts of Talos system extensions.",
        ),
        "platform": attr.string(
            mandatory = True,
            values = ["metal", "nocloud"],
            doc = "Talos base image profile.",
        ),
        "_runner": attr.label(
            default = Label("//tools/rules_talos/cmd/talos_image"),
            executable = True,
            cfg = config.exec(exec_group = "imager"),
        ),
    },
    exec_groups = {
        "imager": exec_group(toolchains = [_TALOS, _COREUTILS, _TAR]),
    },
)
