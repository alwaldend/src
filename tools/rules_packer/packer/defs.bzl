"""Packer executable and test targets with declared templates and plugins."""

load(":plugins.bzl", "PackerPluginInfo")

_LAUNCHER = Label("//" + Label(":defs.bzl").package.removesuffix("packer") + "cmd/packer:packer")

def _runfile(ctx, file):
    if file.short_path.startswith("../"):
        return file.short_path[3:]
    return ctx.workspace_name + "/" + file.short_path

def _packer_impl(ctx):
    executable = ctx.actions.declare_file(ctx.label.name)
    config = ctx.actions.declare_file(ctx.label.name + ".json")
    owner = _runfile(ctx, config).split("/", 1)[0]
    chdir = ctx.attr.chdir or ctx.label.package or "."
    if chdir.startswith("/") or ".." in chdir.split("/"):
        fail("chdir must be relative to the consuming repository", attr = "chdir")

    plugins = {}
    plugin_files = []
    for target in ctx.attr.plugins:
        info = target[PackerPluginInfo]
        if info.source in plugins:
            fail("duplicate Packer plugin source: " + info.source, attr = "plugins")
        plugins[info.source] = _runfile(ctx, info.binary)
        plugin_files.append(info.binary)

    templates = {file: True for file in ctx.files.srcs}
    files = depset(ctx.files.srcs + ctx.files.data).to_list()
    ctx.actions.write(config, json.encode({
        "packer": _runfile(ctx, ctx.executable.packer),
        "workspace": owner,
        "chdir": chdir,
        "arguments": ctx.attr.arguments,
        "template": ctx.attr.template,
        "plugins": plugins,
        "inputs": [{
            "runfile": _runfile(ctx, file),
            "copy": file in templates,
        } for file in files],
    }) + "\n")
    ctx.actions.symlink(
        output = executable,
        target_file = ctx.executable._launcher,
        is_executable = True,
    )
    runfiles = ctx.runfiles(files = files + plugin_files + [config, ctx.executable.packer]).merge_all([
        target[DefaultInfo].default_runfiles
        for target in [ctx.attr.packer] + ctx.attr.data
    ])
    return [DefaultInfo(
        executable = executable,
        files = depset([executable, config]),
        runfiles = runfiles,
    )]

_ATTRS = {
    "arguments": attr.string_list(doc = "Fixed Packer arguments. Invocation arguments follow these."),
    "chdir": attr.string(doc = "Working directory relative to the consuming repository. Defaults to the target package."),
    "data": attr.label_list(allow_files = True, doc = "Supporting files staged as links, such as provisioning scripts and ISOs."),
    "packer": attr.label(mandatory = True, executable = True, cfg = "target", doc = "Packer CLI executable."),
    "plugins": attr.label_list(providers = [PackerPluginInfo], doc = "Packer plugin targets to install locally."),
    "srcs": attr.label_list(allow_files = True, doc = "Template and variable files copied into the working tree."),
    "template": attr.string(doc = "Optional template file or directory passed after all other arguments."),
    "_launcher": attr.label(default = _LAUNCHER, executable = True, cfg = "target"),
}

packer_binary = rule(
    implementation = _packer_impl,
    attrs = _ATTRS,
    executable = True,
    doc = "Run a Packer command with declared templates and locally installed plugins.",
)

packer_test = rule(
    implementation = _packer_impl,
    attrs = _ATTRS,
    test = True,
    doc = "Check a Packer template using the same runtime inputs as packer_binary.",
)

_DEFAULT_BINARIES = {
    "build": ["build"],
    "fmt_check": ["fmt", "-check"],
    "validate": ["validate"],
}

_DEFAULT_TESTS = {"fmt": ["fmt", "-check"]}

def packer_binary_map(name, args = _DEFAULT_BINARIES, template = ".", **kwargs):
    """Define explicitly named Packer commands for a template."""
    for command, arguments in args.items():
        packer_binary(name = name + "." + command, arguments = arguments, template = template, **kwargs)

def packer_test_map(name, args = _DEFAULT_TESTS, template = ".", validate = False, size = "small", **kwargs):
    """Check template formatting and optionally run Packer validation."""
    if validate:
        args = {"validate": ["validate"]} | args
    for command, arguments in args.items():
        packer_test(name = name + "." + command + "_test", arguments = arguments, template = template, size = size, **kwargs)
