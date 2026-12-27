"""Runtime toolchain types, implementations and executable bindings."""

load("@platforms//host:constraints.bzl", "HOST_CONSTRAINTS")

def _toolchain_impl(ctx):
    return [
        DefaultInfo(files = depset([ctx.executable.src])),
        platform_common.ToolchainInfo(
            executable = ctx.executable.src,
            default_info = ctx.attr.src[DefaultInfo],
            env = {},
        ),
    ]

local_tools_toolchain = rule(
    implementation = _toolchain_impl,
    attrs = {"src": attr.label(executable = True, cfg = "target", allow_files = True, mandatory = True)},
)

def _installed(name, toolchain_type, execution = False):
    settings = [Label("//tools/bazel_configs:local_tools_enabled")]
    if execution:
        settings.append(Label("//tools/bazel_configs:local_tools_exec_enabled"))
    native.toolchain(
        name = name + (".installed_exec" if execution else ".installed"),
        toolchain_type = toolchain_type,
        toolchain = ":" + name + ".host",
        exec_compatible_with = HOST_CONSTRAINTS,
        target_settings = settings,
    )

def local_tools_register(binaries):
    """Register installed tools ahead of source fallbacks in :all order."""
    for target, tool in binaries.items():
        native.toolchain_type(name = tool.name, visibility = ["//visibility:public"])
        native.toolchain(
            name = tool.name + ".source",
            toolchain_type = ":" + tool.name,
            toolchain = str(target) + ".source",
        )
        if not tool.installed or len(HOST_CONSTRAINTS) != 2:
            continue
        local_tools_toolchain(name = tool.name + ".host", src = "bin/" + tool.name)
        _installed(tool.name, ":" + tool.name)
        if tool.exec_type:
            _installed(tool.name, tool.exec_type, execution = True)

def local_tools_executable(toolchain_type):
    """Create an executable rule bound to exactly one toolchain type."""

    def _binary_impl(ctx):
        tool = ctx.toolchains[toolchain_type]
        out = ctx.actions.declare_file(ctx.label.name)
        ctx.actions.symlink(output = out, target_file = tool.executable, is_executable = True)
        return [DefaultInfo(executable = out, runfiles = tool.default_info.default_runfiles)]

    return rule(implementation = _binary_impl, executable = True, toolchains = [toolchain_type])
