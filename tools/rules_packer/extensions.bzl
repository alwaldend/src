"""Fetch pinned Packer plugin archives during Bazel repository fetching."""

load("//tools/rules_packer/packer:plugins.bzl", "packer_plugin_source_valid")

_PLATFORMS = {
    "linux_amd64": ["@platforms//os:linux", "@platforms//cpu:x86_64"],
    "linux_arm64": ["@platforms//os:linux", "@platforms//cpu:aarch64"],
}

_BUILD = """\
load({rule}, "packer_plugin")

packer_plugin(
    name = "plugin",
    source = {source},
    src = {binary},
    target_compatible_with = {constraints},
    visibility = ["//visibility:public"],
)
"""

def _archive_impl(ctx):
    ctx.download_and_extract(
        url = ctx.attr.urls,
        output = "archive",
        integrity = ctx.attr.integrity,
    )
    binary = "archive/" + ctx.attr.binary
    if not ctx.path(binary).exists:
        fail("plugin archive did not contain {}".format(ctx.attr.binary))
    ctx.file("BUILD.bazel", _BUILD.format(
        rule = repr(str(ctx.attr._plugin_rule)),
        source = repr(ctx.attr.source),
        binary = repr(binary),
        constraints = repr(_PLATFORMS[ctx.attr.platform]),
    ))
    return ctx.repo_metadata(reproducible = True)

_archive = repository_rule(
    implementation = _archive_impl,
    attrs = {
        "binary": attr.string(mandatory = True),
        "integrity": attr.string(mandatory = True),
        "platform": attr.string(mandatory = True),
        "source": attr.string(mandatory = True),
        "urls": attr.string_list(mandatory = True),
        "_plugin_rule": attr.label(default = Label("//tools/rules_packer/packer:plugins.bzl")),
    },
)

def _validate_archive(tag):
    if not packer_plugin_source_valid(tag.source):
        fail("{}: expected a lowercase host/namespace/name plugin source".format(tag.name))
    if tag.platform not in _PLATFORMS:
        fail("{}: unsupported Packer plugin platform {}".format(tag.name, tag.platform))
    version = tag.version.split(".")
    if len(version) != 3 or not all([part and part.isdigit() for part in version]):
        fail("{}: version must be an exact major.minor.patch release".format(tag.name))
    if not tag.urls or not all([url.startswith("https://") for url in tag.urls]):
        fail("{}: plugin archives require HTTPS URLs".format(tag.name))
    if not tag.integrity.startswith("sha256-") or len(tag.integrity) != 51:
        fail("{}: integrity must be a SHA-256 SRI checksum".format(tag.name))
    if "\\" in tag.binary or any([part in ["", ".", ".."] for part in tag.binary.split("/")]):
        fail("{}: binary must be relative to the extracted archive".format(tag.name))

def _packer_plugins_impl(ctx):
    repositories = {}
    selections = {}
    versions = {}
    root_deps = []
    root_dev_deps = []
    for module in ctx.modules:
        for tag in module.tags.archive:
            _validate_archive(tag)
            if tag.name in repositories:
                fail("duplicate plugin repository name: " + tag.name)
            if tag.source in versions and versions[tag.source] != tag.version:
                fail("conflicting plugin versions for {}: {} and {}".format(tag.source, versions[tag.source], tag.version))
            selection = (tag.source, tag.platform)
            if selection in selections:
                fail("duplicate plugin archive for {} on {}".format(tag.source, tag.platform))
            selections[selection] = True
            versions[tag.source] = tag.version
            repositories[tag.name] = tag
            if module.is_root:
                direct_deps = root_dev_deps if ctx.is_dev_dependency(tag) else root_deps
                direct_deps.append(tag.name)

    for name, tag in repositories.items():
        _archive(
            name = name,
            binary = tag.binary,
            integrity = tag.integrity,
            platform = tag.platform,
            source = tag.source,
            urls = tag.urls,
        )
    return ctx.extension_metadata(
        root_module_direct_deps = root_deps,
        root_module_direct_dev_deps = root_dev_deps,
        reproducible = True,
    )

packer_plugins = module_extension(
    implementation = _packer_plugins_impl,
    tag_classes = {
        "archive": tag_class(attrs = {
            "binary": attr.string(mandatory = True, doc = "Plugin executable path relative to the extracted archive."),
            "integrity": attr.string(mandatory = True, doc = "SHA-256 SRI checksum of the release archive."),
            "name": attr.string(mandatory = True, doc = "Generated repository name exposing :plugin."),
            "platform": attr.string(mandatory = True, doc = "Packer platform name, linux_amd64 or linux_arm64."),
            "source": attr.string(mandatory = True, doc = "Canonical Packer plugin address."),
            "urls": attr.string_list(mandatory = True, doc = "Immutable HTTPS URLs for the same plugin archive."),
            "version": attr.string(mandatory = True, doc = "Exact plugin release version, without a leading v."),
        }),
    },
    doc = "Download explicitly pinned Packer plugins with Bazel's verified downloader.",
)
