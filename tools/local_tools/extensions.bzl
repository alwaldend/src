"""Generate a toolchain for each standalone developer tool."""

def local_tools_directory(rctx):
    """Return the host's configured absolute directory or an empty string."""
    directory = rctx.getenv("LOCAL_TOOL_DIR", "")
    return directory if directory.startswith("/") else ""

def _readable_file(rctx, path):
    for check in ["-f", "-r"]:
        if rctx.execute(["/usr/bin/test", check, path], timeout = 5).return_code:
            return False
    return True

def local_tools_find(rctx, binary):
    """Track one helper in the configured installation directory.

    Returns:
        The absolute executable path, or None to build from source.
    """
    directory = local_tools_directory(rctx)
    if not directory:
        return None
    path = directory + "/" + binary
    if not rctx.path(path).exists:
        rctx.watch(path)
        return None

    # Watching a file can read its contents. Never hash a pipe or device.
    if not _readable_file(rctx, path):
        rctx.path(directory).readdir(watch = "yes")

        # A same-name repair of an unreadable file leaves the listing unchanged.
        stamp = directory + "/." + binary + ".repair"
        if not rctx.path(stamp).exists or _readable_file(rctx, stamp):
            rctx.watch(stamp)
        return None
    rctx.watch(path)
    if rctx.execute(["/usr/bin/test", "-x", path], timeout = 5).return_code:
        return None
    return path

def _repo_impl(ctx):
    rules = Label(":toolchain.bzl")
    definitions = [
        'load("%s", "local_tools_executable")' % rules,
        "LOCAL_TOOL_DIR = %r" % local_tools_directory(ctx),
    ]
    entries = []
    for index, (target, name) in enumerate(ctx.attr.binaries.items()):
        path = local_tools_find(ctx, name)
        if path:
            ctx.symlink(path, "bin/" + name)

        # Each rule must be bound to a top-level symbol before Bazel can use it.
        definitions.append('_binary_%d = local_tools_executable(Label("//:%s"))' % (index, name))
        entries.append("    Label(%r): struct(name = %r, binary = _binary_%d, installed = %r, exec_type = %r)," % (
            str(target),
            name,
            index,
            bool(path),
            ctx.attr.exec_types.get(name),
        ))
    ctx.file("tools.bzl", "\n".join(definitions + ["BINARIES = {"] + entries + ["}", ""]))
    ctx.file("BUILD.bazel", """
load("{rules}", "local_tools_register")
load(":tools.bzl", "BINARIES")

exports_files(["tools.bzl"])
local_tools_register(BINARIES)
""".format(rules = rules))

_local_tools = repository_rule(
    implementation = _repo_impl,
    attrs = {
        "binaries": attr.label_keyed_string_dict(),
        "exec_types": attr.string_dict(),
    },
    local = True,
)

def _extension_impl(ctx):
    binaries = {}
    exec_types = {}
    for mod in ctx.modules:
        if not mod.is_root:
            continue
        for tool in mod.tags.binary:
            if not tool.name.replace("-", "").replace("_", "").isalnum():
                fail("Invalid local executable name %r" % tool.name)
            if tool.target in binaries or tool.name in binaries.values():
                fail("Duplicate local tool %s or target %s" % (tool.name, tool.target))
            binaries[tool.target] = tool.name
            if tool.exec_type:
                exec_types[tool.name] = str(tool.exec_type)
    _local_tools(name = "local_tools", binaries = binaries, exec_types = exec_types)
    return ctx.extension_metadata(reproducible = True)

local_tools = module_extension(
    implementation = _extension_impl,
    tag_classes = {
        "binary": tag_class(attrs = {
            "name": attr.string(mandatory = True),
            "target": attr.label(mandatory = True),
            "exec_type": attr.label(),
        }),
    },
)
