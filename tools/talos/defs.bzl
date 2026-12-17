"""Local Talos disk assembly."""

_COREUTILS = "@aspect_bazel_lib//lib:coreutils_toolchain_type"
_TAR = "@aspect_bazel_lib//lib:tar_toolchain_type"
_TALOS = Label("//tools/talos:toolchain_type")

TalosInstallerInfo = provider(
    doc = "Publication inputs for upgrades without building the OCI layout.",
    fields = {
        "inventory": "Digest-pinned installer inventory.",
        "extensions": "Names reported by Talos for the installed extensions.",
    },
)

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
    inventory = ctx.file.inventory
    names = ctx.attr.named_extensions.values()
    if inventory and (not ctx.file.installer_base or ctx.attr.extensions):
        fail("a published installer requires installer_base and only named extensions")
    if "" in names or len(depset(names).to_list()) != len(names):
        fail("extension names must be nonempty and unique")
    for extension in ctx.attr.extensions + ctx.attr.named_extensions.keys():
        files = extension[DefaultInfo].files.to_list()
        if len(files) != 1 or not files[0].is_directory:
            fail("expected one OCI layout directory from %s" % extension.label, attr = "extensions")
        extensions.append(files[0])

    base = ctx.file.installer_base
    if base and not base.is_directory:
        fail("expected an OCI layout directory", attr = "installer_base")
    artifact = ctx.actions.declare_file(ctx.label.name + (".tar" if base else ".raw.xz"))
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
    args.add(artifact)
    if base:
        args.add(base.path)
    args.add_all(extensions, expand_directories = False)

    ctx.actions.run(
        executable = ctx.executable._runner,
        arguments = [args],
        inputs = depset([imager, coreutils] + extensions + ([base] if base else []), transitive = [tar.default.files]),
        outputs = [artifact],
        exec_group = "imager",
        execution_requirements = {"block-network": "1"},
        mnemonic = "TalosImage",
        progress_message = "Assembling Talos image %{label}",
    )
    if not base:
        return [DefaultInfo(files = depset([artifact]))]

    layout = ctx.actions.declare_directory(ctx.label.name + ".oci")
    ctx.actions.run(
        executable = toolchains["@rules_oci//oci:regctl_toolchain_type"].regctl_info.binary,
        arguments = ["image", "import", "ocidir://" + layout.path + ":local", artifact.path],
        inputs = [artifact],
        outputs = [layout],
        exec_group = "imager",
        execution_requirements = {"block-network": "1"},
        mnemonic = "TalosInstallerLayout",
    )
    result = [DefaultInfo(files = depset([layout]))]
    if inventory:
        result.append(TalosInstallerInfo(inventory = inventory, extensions = names))
    return result

talos_image = rule(
    implementation = _talos_image_impl,
    doc = "Assemble a Talos boot disk or installer from local OCI layouts.",
    attrs = {
        "arch": attr.string(
            default = "amd64",
            values = ["amd64", "arm64"],
            doc = "Guest architecture. Extensions must match this architecture.",
        ),
        "extensions": attr.label_list(
            doc = "Single-platform OCI layouts of Talos system extensions.",
        ),
        "named_extensions": attr.label_keyed_string_dict(
            doc = "Extension OCI layouts mapped to their Talos runtime names.",
        ),
        "inventory": attr.label(
            allow_single_file = True,
            doc = "Publication inventory for an upgradeable installer.",
        ),
        "installer_base": attr.label(
            allow_single_file = True,
            doc = "Local installer base OCI layout. Selects installer output instead of a boot disk.",
        ),
        "platform": attr.string(
            mandatory = True,
            values = ["metal", "nocloud"],
            doc = "Talos base image profile.",
        ),
        "_runner": attr.label(
            default = Label("//tools/talos/cmd/talos_image"),
            executable = True,
            cfg = config.exec(exec_group = "imager"),
        ),
    },
    exec_groups = {
        "imager": exec_group(toolchains = [_TALOS, _COREUTILS, _TAR, "@rules_oci//oci:regctl_toolchain_type"]),
    },
)
