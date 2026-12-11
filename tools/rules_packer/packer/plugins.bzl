"""Packer plugin binaries and their source addresses."""

PackerPluginInfo = provider(
    doc = "A local executable and the source address Packer uses to find it.",
    fields = {
        "binary": "The Packer plugin executable file.",
        "source": "Canonical Packer plugin address (host/namespace/name).",
    },
)

_SOURCE_CHARACTERS = "abcdefghijklmnopqrstuvwxyz0123456789._-"

def packer_plugin_source_valid(source):
    """Return whether a plugin address has canonical host, namespace, and name components."""
    parts = source.split("/")
    return len(parts) == 3 and all([
        part and part not in [".", ".."] and all([c in _SOURCE_CHARACTERS for c in part.elems()])
        for part in parts
    ])

def _packer_plugin_impl(ctx):
    if not packer_plugin_source_valid(ctx.attr.source):
        fail("expected a lowercase host/namespace/name address", attr = "source")
    if ctx.file.src.is_directory:
        fail("expected a single plugin executable", attr = "src")
    return [
        DefaultInfo(files = depset([ctx.file.src])),
        PackerPluginInfo(binary = ctx.file.src, source = ctx.attr.source),
    ]

packer_plugin = rule(
    implementation = _packer_plugin_impl,
    attrs = {
        "source": attr.string(mandatory = True, doc = "Packer plugin source address."),
        "src": attr.label(allow_single_file = True, mandatory = True, doc = "Plugin executable file."),
    },
    doc = "Associate a locally supplied Packer plugin executable with its source address.",
)
