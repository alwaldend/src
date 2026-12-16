"""Bazel actions for Android platform builds."""

load("@bazel_skylib//rules:common_settings.bzl", "BuildSettingInfo")

def _source_root(srcs):
    if len(srcs) == 1 and srcs[0].is_directory:
        return srcs[0].path
    entry = "build/soong/soong_ui.bash"
    roots = [f.path.removesuffix(entry).rstrip("/") or "." for f in srcs if f.path == entry or f.path.endswith("/" + entry)]
    if len(roots) != 1:
        fail("srcs must provide one Android source tree containing " + entry)
    return roots[0]

def _soong_build_impl(ctx):
    if not ctx.attr.build_datetime.isdigit():
        fail("build_datetime must be Unix seconds")
    for key in ["product", "release", "build_number"]:
        if not getattr(ctx.attr, key):
            fail(key + " must be nonempty")
    outputs = []
    for path in ctx.attr.artifacts:
        if any([part in ["", ".", ".."] for part in path.split("/")]):
            fail("expected a relative OUT_DIR file path: " + path)
        outputs.append(ctx.actions.declare_file(ctx.label.name + "/" + path))

    config = {
        "Root": _source_root(ctx.files.srcs),
        "Output": outputs[0].path.removesuffix("/" + ctx.attr.artifacts[0]),
        "Artifacts": ctx.attr.artifacts,
        "Goals": ctx.attr.goals,
        "Tools": [tool.path for tool in ctx.files.tools],
        "Environment": [
            "TARGET_PRODUCT=" + ctx.attr.product,
            "TARGET_RELEASE=" + ctx.attr.release,
            "TARGET_BUILD_VARIANT=" + ctx.attr.variant,
            "TARGET_BUILD_TYPE=release",
            "TARGET_BUILD_APPS=",
            "BUILD_DATETIME=" + ctx.attr.build_datetime,
            "BUILD_NUMBER=" + ctx.attr.build_number,
            "BUILD_USERNAME=android-user",
            "BUILD_HOSTNAME=r-0123456789abcdef-0123",
            "LANG=C.UTF-8",
            "TZ=UTC",
        ],
    }
    incremental = ctx.attr._incremental[BuildSettingInfo].value
    requirements = {"block-network": "1", "no-remote": "1"}
    arguments = [json.encode(config)]
    if incremental:
        requirements.update({"supports-workers": "1", "requires-worker-protocol": "json"})
        params = ctx.actions.args()
        params.add(arguments[0])
        params.use_param_file("@%s", use_always = True)
        params.set_param_file_format("multiline")
        arguments = [params]
    ctx.actions.run(
        executable = ctx.executable._launcher,
        inputs = ctx.files.srcs,
        tools = ctx.files.tools,
        outputs = outputs,
        arguments = arguments,
        mnemonic = "SoongIncremental" if incremental else "SoongBuild",
        execution_requirements = requirements,
        use_default_shell_env = False,
    )
    return [DefaultInfo(files = depset(outputs))]

soong_build = rule(
    implementation = _soong_build_impl,
    doc = "Run Android's Soong driver and publish selected OUT_DIR files.",
    attrs = {
        "artifacts": attr.string_list(mandatory = True, allow_empty = False, doc = "Regular files relative to OUT_DIR."),
        "build_datetime": attr.string(mandatory = True, doc = "Fixed Unix timestamp in seconds."),
        "build_number": attr.string(mandatory = True, doc = "Android build identifier."),
        "goals": attr.string_list(doc = "Build goals passed to Soong, empty for the default build."),
        "product": attr.string(mandatory = True, doc = "Android lunch product."),
        "release": attr.string(mandatory = True, doc = "Android release configuration."),
        "srcs": attr.label_list(allow_files = True, mandatory = True, allow_empty = False, doc = "Complete Android tree artifact or source files."),
        "tools": attr.label_list(allow_files = True, cfg = "exec", doc = "Standalone host executables placed on PATH by basename."),
        "variant": attr.string(mandatory = True, values = ["eng", "user", "userdebug"], doc = "Android build variant."),
        "_incremental": attr.label(default = "//tools/soong:incremental"),
        "_launcher": attr.label(default = "//tools/soong/cmd/soong", executable = True, cfg = "exec"),
    },
)

def _soong_host_tools_impl(rctx):
    tools = ["cat", "chrt", "date", "dirname", "mkdir", "rm", "sed", "uname"]
    for tool in tools:
        path = rctx.path("/usr/bin/" + tool)
        if not path.exists:
            fail("Soong bootstrap requires " + str(path))
        rctx.symlink(path, tool)
    rctx.file("BUILD.bazel", """
filegroup(
    name = "bootstrap",
    srcs = %s,
    visibility = ["//visibility:public"],
)
""" % repr(tools))

soong_host_tools = repository_rule(
    implementation = _soong_host_tools_impl,
    local = True,
    doc = "Expose the Linux utilities used by the GrapheneOS shell and Microfactory bootstrap.",
)
