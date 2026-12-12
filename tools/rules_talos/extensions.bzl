"""Resolve and register digest-pinned Talos imagers by execution platform."""

load("@rules_oci//oci:pull.bzl", "oci_pull")

_CPUS = {
    "linux/amd64": "x86_64",
    "linux/arm64": "aarch64",
}

_TOOLCHAIN = """
talos_imager_toolchain(
    name = "{name}_impl",
    imager = "@{repo}",
)

toolchain(
    name = "{name}",
    exec_compatible_with = ["@platforms//os:linux", "@platforms//cpu:{cpu}"],
    toolchain = ":{name}_impl",
    toolchain_type = "{toolchain_type}",
    visibility = ["//visibility:public"],
)
"""

def _toolchains_impl(ctx):
    build = ['load("{}", "talos_imager_toolchain")'.format(Label("//tools/rules_talos/talos:defs.bzl"))]
    for platform, repo in ctx.attr.imagers.items():
        build.append(_TOOLCHAIN.format(
            name = platform.replace("/", "_"),
            repo = repo,
            cpu = _CPUS[platform],
            toolchain_type = Label("//tools/rules_talos/talos:toolchain_type"),
        ))
    ctx.file("BUILD.bazel", "\n".join(build))
    return ctx.repo_metadata(reproducible = True)

_toolchains = repository_rule(
    implementation = _toolchains_impl,
    attrs = {"imagers": attr.string_dict(mandatory = True)},
)

def _talos_imager_impl(module_ctx):
    pins = []
    for mod in module_ctx.modules:
        if mod.tags.toolchain and not mod.is_root:
            fail("only the root module can select Talos imagers")
        pins.extend(mod.tags.toolchain)
    if not pins:
        lock = json.decode(module_ctx.read(Label("//tools/rules_talos:toolchains.json")))
        pins = [struct(**entry) for entry in lock["toolchains"]]

    imagers = {}
    for pin in pins:
        if pin.platform not in _CPUS:
            fail("unsupported execution platform: " + pin.platform)
        if pin.platform in imagers:
            fail("duplicate execution platform: " + pin.platform)
        if not pin.image.strip() or "@" in pin.image:
            fail("expected an OCI image reference without an embedded digest")
        algorithm, _, checksum = pin.digest.partition(":")
        if algorithm != "sha256" or len(checksum) != 64 or not all([c in "0123456789abcdef" for c in checksum.elems()]):
            fail("expected a SHA-256 digest in the form sha256:<64 lowercase hex digits>")

        repo = "talos_imager_" + pin.platform.replace("/", "_")
        imagers[pin.platform] = repo
        oci_pull(
            name = repo,
            digest = pin.digest,
            image = pin.image,
            is_bzlmod = True,
            platforms = [pin.platform],
        )
    _toolchains(name = "talos_imager_toolchains", imagers = imagers)
    return module_ctx.extension_metadata(reproducible = True)

talos_imager = module_extension(
    implementation = _talos_imager_impl,
    tag_classes = {
        "toolchain": tag_class(
            doc = "Replace the default set of Talos imagers with one tag per execution platform in the root module.",
            attrs = {
                "digest": attr.string(mandatory = True, doc = "SHA-256 digest of the imager."),
                "image": attr.string(mandatory = True, doc = "OCI image reference with an optional tag."),
                "platform": attr.string(mandatory = True, doc = "OCI execution platform of the imager."),
            },
        ),
    },
)
