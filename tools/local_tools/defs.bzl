"""Declare a repository tool beside the source executable it installs."""

load("@bazel_skylib//lib:shell.bzl", "shell")
load("@bazel_skylib//rules:native_binary.bzl", "native_binary")
load("@local_tools//:tools.bzl", "BINARIES", "LOCAL_TOOL_DIR")
load(":toolchain.bzl", "local_tools_toolchain")

def local_tools_binary(name, src, install = "install", visibility = None):
    """Expose the selected binary and an explicit, always-from-source installer."""
    target = native.package_relative_label(":" + name)
    tool = BINARIES.get(target)
    if not tool:
        fail("Declare %s with local_tools.binary in the root module" % target)
    local_tools_toolchain(
        name = name + ".source",
        src = src,
        visibility = ["//tools/local_tools:__pkg__"],
    )
    tool.binary(name = name, visibility = visibility)
    _installer(install, {src: tool.name}, visibility)

def local_tools_cache(name):
    """Refresh every declared binary from its owning package's source binding."""
    _installer(name, {str(target) + ".source": tool.name for target, tool in BINARIES.items()})

def _installer(name, sources, visibility = None):
    args = ["--cache"]
    for src, binary in sources.items():
        args.extend(["--source", "$(rootpath %s)" % src, "--name", binary])
    if LOCAL_TOOL_DIR:
        args.extend(["--directory", shell.quote(LOCAL_TOOL_DIR.replace("$", "$$"))])
    native_binary(
        name = name,
        src = Label("//tools/file_installer/cmd/install_binary"),
        args = args,
        data = sources.keys(),
        visibility = visibility,
    )

_EXEC_SETTING = "//tools/bazel_configs:local_tools_exec"

def _enable_exec_impl(_settings, attr):
    return {_EXEC_SETTING: attr.enabled}

_enable_exec = transition(
    implementation = _enable_exec_impl,
    inputs = [],
    outputs = [_EXEC_SETTING],
)

def _data_impl(ctx):
    return [ctx.attr.src[0][DefaultInfo]]

_data = rule(
    implementation = _data_impl,
    attrs = {
        "enabled": attr.bool(mandatory = True),
        "src": attr.label(mandatory = True, cfg = _enable_exec),
        "_allowlist_function_transition": attr.label(default = "@bazel_tools//tools/allowlists/function_transition_allowlist"),
    },
)

def local_tools_data(name, src, visibility = None):
    """Allow installed generators only for this command's data on the host."""

    # Keep the original build configuration for source tools. A second
    # configuration can rebuild the generator and its compiler dependencies.
    has_generator = any([tool.installed and tool.exec_type for tool in BINARIES.values()])
    _data(
        name = name,
        src = src,
        enabled = select({
            Label("//tools/bazel_configs:local_tools_enabled"): has_generator,
            "//conditions:default": False,
        }),
        visibility = visibility,
    )
