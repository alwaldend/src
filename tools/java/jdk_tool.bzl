"""Select a command-line tool and its files from a Bazel Java runtime."""

load("@rules_java//java/common:java_common.bzl", "java_common")

def _jdk_tool_impl(ctx):
    runtime = ctx.attr.runtime[java_common.JavaRuntimeInfo]
    suffix = ".exe" if runtime.java_executable_exec_path.endswith(".exe") else ""
    path = runtime.java_home + "/bin/" + ctx.attr.tool + suffix
    tools = [file for file in runtime.files.to_list() if file.path == path]
    if len(tools) != 1:
        fail("expected {} in {}".format(path, ctx.attr.runtime.label))
    executable = ctx.actions.declare_file(ctx.label.name + suffix)
    ctx.actions.symlink(output = executable, target_file = tools[0], is_executable = True)
    return [DefaultInfo(
        executable = executable,
        runfiles = ctx.runfiles(transitive_files = runtime.files),
    )]

jdk_tool = rule(
    implementation = _jdk_tool_impl,
    executable = True,
    attrs = {
        "runtime": attr.label(mandatory = True, providers = [java_common.JavaRuntimeInfo]),
        "tool": attr.string(mandatory = True),
    },
)
