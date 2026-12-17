"""Bazel actions for Android platform builds."""

load("@bazel_skylib//rules:common_settings.bzl", "BuildSettingInfo")

def _source_root(srcs, entry):
    if len(srcs) == 1 and srcs[0].is_directory:
        return srcs[0].path

    roots = [f.path.removesuffix(entry).rstrip("/") or "." for f in srcs if f.path == entry or f.path.endswith("/" + entry)]
    if len(roots) != 1:
        fail("srcs must provide one Android source tree containing " + entry)
    return roots[0]

def _product_environment(ctx):
    if not ctx.attr.build_datetime.isdigit():
        fail("build_datetime must be Unix seconds")
    for key in ["product", "release", "build_number"]:
        if not getattr(ctx.attr, key):
            fail(key + " must be nonempty")
    environment = [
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
        "SOONG_NINJA=ninja",
        "GOWORK=off",
        "GO111MODULE=off",
        "GOTOOLCHAIN=local",
    ]
    if ctx.attr.go_memory_limit:
        environment.append("GOMEMLIMIT=" + ctx.attr.go_memory_limit)
    return environment

def _soong_build_impl(ctx):
    jobs = ctx.attr._jobs[BuildSettingInfo].value
    if jobs < 0:
        fail("//tools/soong:jobs must be nonnegative")
    args = ctx.attr.goals + (["-j" + str(jobs)] if jobs else [])
    return _run_soong(ctx, "build/soong/soong_ui.bash", ctx.attr.artifacts, args, _product_environment(ctx))

def _soong_graph_impl(ctx):
    product = ctx.attr.product
    artifacts = [
        "combined-" + product + ".ninja",
        "build-" + product + ".ninja",
        "build-" + product + "-package.ninja",
        "soong/build." + product + ".ninja",
    ] + ["soong/build.{}.{}.ninja".format(product, i) for i in range(10)]
    return _run_soong(ctx, "build/soong/soong_ui.bash", ["out/" + path for path in artifacts], artifacts, _product_environment(ctx), ctx.file._graph)

def _soong_bootstrap_impl(ctx):
    args = []
    for name, package in ctx.attr.commands.items():
        if "/" in name or not package:
            fail("expected a command basename and Go package")
        args.extend([name, package])
    return _run_soong(ctx, "build/soong/scripts/microfactory.bash", ctx.attr.commands.keys(), args, [], ctx.file._bootstrap)

def _soong_blueprint_impl(ctx):
    return _run_soong(
        ctx,
        "build/soong/go.work",
        ["host/linux-x86/bin/soong_build"],
        [],
        [],
        ctx.file._bootstrap,
        ctx.files._driver,
    )

def _run_soong(ctx, entry, artifacts, args, environment, bootstrap = None, driver = []):
    outputs = []
    for path in artifacts:
        if any([part in ["", ".", ".."] for part in path.split("/")]):
            fail("expected a relative OUT_DIR file path: " + path)
        outputs.append(ctx.actions.declare_file(ctx.label.name + "/" + path))

    config = {
        "Output": outputs[0].path.removesuffix("/" + artifacts[0]),
        "Artifacts": artifacts,
        "Goals": args,
        "Tools": [tool.path for tool in ctx.files.tools],
        "Environment": environment,
    }
    tools = list(driver)
    inputs = ctx.files.srcs
    if ctx.file.checkout_lock:
        if inputs:
            fail("provide either checkout_lock or srcs")

        # Invalidate the action on source changes. Soong and Ninja track
        # toolchains inside the checkout along with other source inputs.
        config["CheckoutLock"] = ctx.file.checkout_lock.path
        inputs = [ctx.file.checkout_lock]
    else:
        config["Root"] = _source_root(ctx.files.srcs, entry)
    if bootstrap:
        tools.append(bootstrap)
        config["Bootstrap"] = bootstrap.path
    config["StateTools"] = [tool.path for tool in tools]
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
        inputs = inputs,
        tools = ctx.files.tools + tools,
        outputs = outputs,
        arguments = arguments,
        mnemonic = "SoongIncremental" if incremental else "SoongBuild",
        execution_requirements = requirements,
        use_default_shell_env = False,
    )
    return [DefaultInfo(files = depset(outputs))]

_COMMON_ATTRS = {
    "checkout_lock": attr.label(allow_single_file = ["checkout.lock"], doc = "Identity file next to the verified Repo checkout."),
    "srcs": attr.label_list(allow_files = True, doc = "Android tree artifact or source files for the requested action."),
    "tools": attr.label_list(allow_files = True, cfg = "exec", doc = "Standalone host executables placed on PATH by basename."),
    "_incremental": attr.label(default = "//tools/soong:incremental"),
    "_launcher": attr.label(default = "//tools/soong/cmd/soong", executable = True, cfg = "exec"),
}

soong_bootstrap = rule(
    implementation = _soong_bootstrap_impl,
    doc = "Compile host commands with Android's Microfactory library.",
    attrs = _COMMON_ATTRS | {
        "commands": attr.string_dict(mandatory = True, allow_empty = False, doc = "Output basenames mapped to Go package paths."),
        "_bootstrap": attr.label(default = "//tools/soong:bootstrap.bash", allow_single_file = True),
    },
)

soong_blueprint = rule(
    implementation = _soong_blueprint_impl,
    doc = "Compile soong_build with the Android checkout's Blueprint and Ninja.",
    attrs = _COMMON_ATTRS | {
        "_bootstrap": attr.label(default = "//tools/soong:cmd/blueprint/bootstrap.bash", allow_single_file = True),
        "_driver": attr.label(default = "//tools/soong:blueprint_driver"),
    },
)

_PRODUCT_ATTRS = _COMMON_ATTRS | {
    "build_datetime": attr.string(mandatory = True, doc = "Fixed Unix timestamp in seconds."),
    "build_number": attr.string(mandatory = True, doc = "Android build identifier."),
    "go_memory_limit": attr.string(doc = "Optional Go runtime soft memory limit for Soong analysis."),
    "product": attr.string(mandatory = True, doc = "Android lunch product."),
    "release": attr.string(mandatory = True, doc = "Android release configuration."),
    "variant": attr.string(mandatory = True, values = ["eng", "user", "userdebug"], doc = "Android build variant."),
}

soong_graph = rule(
    implementation = _soong_graph_impl,
    doc = "Publish an inspectable combined Soong and Kati graph without building a product.",
    attrs = _PRODUCT_ATTRS | {
        "_graph": attr.label(default = "//tools/soong:graph.bash", allow_single_file = True),
    },
)

soong_build = rule(
    implementation = _soong_build_impl,
    doc = "Run Android's Soong driver and publish selected OUT_DIR files.",
    attrs = _PRODUCT_ATTRS | {
        "artifacts": attr.string_list(mandatory = True, allow_empty = False, doc = "Regular files relative to OUT_DIR."),
        "goals": attr.string_list(doc = "Build goals passed to Soong, empty for the default build."),
        "_jobs": attr.label(default = "//tools/soong:jobs"),
    },
)

def _soong_host_tools_impl(rctx):
    tools = ["cat", "chrt", "date", "dirname", "mkdir", "rm", "sed", "uname"]
    platform = ["bash", "diff", "expr", "git", "hexdump", "hostname", "openssl", "rsync", "sh", "tr", "unzip", "zip"]
    for tool in tools + platform:
        path = rctx.path("/usr/bin/" + tool)
        if tool in tools and not path.exists:
            fail("Soong bootstrap requires " + str(path))
        if path.exists:
            rctx.symlink(path, tool)
    rctx.file("BUILD.bazel", """
filegroup(
    name = "bootstrap",
    srcs = %s,
    visibility = ["//visibility:public"],
)
filegroup(
    name = "platform",
    srcs = [":bootstrap"] + %s,
    visibility = ["//visibility:public"],
)
""" % (repr(tools), repr(platform)))

soong_host_tools = repository_rule(
    implementation = _soong_host_tools_impl,
    local = True,
    doc = "Expose the Linux utilities used by the GrapheneOS shell and Microfactory bootstrap.",
)
