"""Project-local GrapheneBook image rules and development targets."""

load("@aspect_bazel_lib//lib:run_binary.bzl", "run_binary")
load("@bazel_skylib//rules:diff_test.bzl", "diff_test")
load("@bazel_skylib//rules:native_binary.bzl", "native_binary")
load("@rules_go//go:def.bzl", "go_test")
load("@rules_shell//shell:sh_test.bzl", "sh_test")
load("//tools/soong:defs.bzl", "soong_blueprint", "soong_bootstrap", "soong_build", "soong_graph")

visibility("private")

_LINUX = {
    "tags": ["manual"],
    "target_compatible_with": ["@platforms//os:linux", "@platforms//cpu:x86_64"],
}

def _rootpaths(data):
    return ["$(rootpaths {})".format(label) for label in data]

def graphenebook_test(name, src, data):
    """Run a smoke test with its declared artifacts as positional arguments."""
    sh_test(name = name, srcs = [src], data = data, args = _rootpaths(data), **_LINUX)

def graphenebook_boot(name, kernel):
    """Package the kernel and check that unpacking the boot image recovers it."""
    mkbootimg = "@grapheneos//checkout/system/tools/mkbootimg"
    run_binary(
        name = name,
        tool = mkbootimg,
        srcs = [kernel],
        outs = [name + ".img"],
        args = ["--header_version", "4", "--kernel", "$(execpath {})".format(kernel), "--output", "'$@'"],
        **_LINUX
    )
    run_binary(
        name = "unpack_" + name,
        tool = mkbootimg + ":unpack_bootimg",
        srcs = [":" + name],
        outs = ["unpacked/kernel", "unpacked/ramdisk"],
        args = ["--boot_img", "$(execpath :{})".format(name), "--out", "'$(@D)/unpacked'"],
        **_LINUX
    )
    diff_test(name = name + "_test", file1 = kernel, file2 = ":unpacked/kernel", **_LINUX)

def graphenebook_bootstrap(name, blueprint, checkout_lock, commands):
    """Expose the Microfactory and Blueprint outputs and test each stage independently."""
    config = _LINUX | {"checkout_lock": checkout_lock, "tools": ["@soong_host_tools//:bootstrap"]}
    soong_bootstrap(name = name, commands = commands, **config)
    soong_blueprint(name = blueprint, **config)
    graphenebook_test(name = name + "_test", src = "test/bootstrap_test.sh", data = [":" + name])
    graphenebook_test(name = blueprint + "_test", src = "test/soong_build_test.sh", data = [":" + blueprint])

def graphenebook_graph(name, config, checks, size = "medium"):
    """Generate a Soong graph and verify that Ninja has rules for the requested targets."""
    soong_graph(name = name, **(config | _LINUX))
    data = [":" + name, config["checkout_lock"]]
    sh_test(
        name = name + "_test",
        size = size,
        srcs = ["test/graph_test.sh"],
        args = [config["product"]] + _rootpaths(data) + checks,
        data = data,
        **_LINUX
    )

def graphenebook_build(name, config, goals, artifacts):
    """Run the product's full Soong and Ninja build for the selected artifacts."""
    soong_build(
        name = name,
        artifacts = artifacts,
        goals = ["--no-soong-only"] + goals,
        **(config | _LINUX)
    )

def _build_image(ctx, command, tool, inputs, env = {}):
    args = ctx.actions.args()
    args.add(command).add(ctx.outputs.out).add(tool).add_all(inputs)
    ctx.actions.run(
        executable = ctx.executable._builder,
        arguments = [args],
        inputs = inputs,
        tools = [tool],
        outputs = [ctx.outputs.out],
        env = env,
        mnemonic = "GrapheneBook" + command.capitalize(),
        progress_message = "Building %{output}",
    )
    return [DefaultInfo(files = depset([ctx.outputs.out]))]

_IMAGE_ATTRS = {
    "out": attr.output(mandatory = True),
    "_builder": attr.label(default = "//projects/graphenebook/tools/build", executable = True, cfg = "exec"),
}

def _esp_impl(ctx):
    return _build_image(ctx, "esp", ctx.executable.mtools, [ctx.file.bootloader, ctx.file.metadata], {
        "SOURCE_DATE_EPOCH": ctx.attr.build_datetime,
        "TZ": "UTC",
    })

_esp = rule(
    implementation = _esp_impl,
    attrs = _IMAGE_ATTRS | {
        "bootloader": attr.label(mandatory = True, allow_single_file = True),
        "metadata": attr.label(mandatory = True, allow_single_file = True),
        "build_datetime": attr.string(mandatory = True),
        "mtools": attr.label(mandatory = True, executable = True, cfg = "exec"),
    },
)

def _disk_impl(ctx):
    return _build_image(ctx, "disk", ctx.executable._simg2img, [ctx.file.esp] + ctx.files.desktop)

_disk = rule(
    implementation = _disk_impl,
    attrs = _IMAGE_ATTRS | {
        "esp": attr.label(mandatory = True, allow_single_file = True),
        "desktop": attr.label(mandatory = True),
        "_simg2img": attr.label(default = "//third_party/com_github_google_android_cuttlefish:simg2img", executable = True, cfg = "exec"),
    },
)

def _image_test(name, src, size, inputs):
    data = [":" + name] + inputs
    go_test(
        name = name + "_test",
        size = size,
        srcs = [src],
        args = _rootpaths(data),
        data = data,
        rundir = ".",
        **_LINUX
    )

def graphenebook_esp(name, out, bootloader, metadata, build_datetime):
    """Format the EFI partition and check its contents against the pinned bootloader."""
    mtools = "//third_party/com_github_google_android_cuttlefish:mtools"
    _esp(
        name = name,
        out = out,
        bootloader = bootloader,
        metadata = metadata,
        build_datetime = build_datetime,
        mtools = mtools,
        **_LINUX
    )
    _image_test(name, "test/esp_test.go", "small", [mtools, bootloader, metadata])

def graphenebook_disk(name, out, esp, desktop):
    """Assemble the raw disk and check its partitions against the input images."""
    _disk(name = name, out = out, esp = esp, desktop = desktop, **_LINUX)
    _image_test(name, "test/disk_test.go", "large", [esp, desktop])

def graphenebook_dev(name, host, cvd, desktop):
    """Pass the Cuttlefish tools and images before the user's launcher arguments."""
    data = [
        host,
        cvd,
        "//third_party/com_github_google_android_cuttlefish:cf_vhost_user_input",
        "//third_party/com_github_google_android_cuttlefish:cvdalloc",
        desktop,
    ]
    native_binary(
        name = name,
        src = "//projects/graphenebook/tools/dev",
        out = name + "_/" + name,
        args = _rootpaths(data) + ["--"],
        data = data,
        **_LINUX
    )
