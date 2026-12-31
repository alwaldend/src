"""Project-local GrapheneBook image rules and development targets."""

load("@aspect_bazel_lib//lib:copy_to_directory.bzl", "copy_to_directory")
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

def graphenebook_firmware(name, archive, files):
    """Extract exact vendor archive members and install them at Linux firmware paths."""
    extracted = name + "_extracted"
    run_binary(
        name = extracted,
        tool = "//third_party/com_github_ip7z_7zip:sevenzip",
        srcs = [archive],
        outs = [extracted + "/" + path for path in files],
        args = [
            "x",
            "-bso0",
            "-bd",
            "-y",
            "-spd",
            "-o$(RULEDIR)/" + extracted,
            "$(execpath {})".format(archive),
        ] + files.keys(),
        **_LINUX
    )
    copy_to_directory(
        name = name,
        srcs = [":" + extracted],
        replace_prefixes = {extracted + "/" + path: dest for path, dest in files.items()},
        **_LINUX
    )
    _image_test(name, "test/firmware_test.go", "small", [])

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

def _build_image(ctx, command, tool, inputs, env = {}, extra_tools = [], extra_args = []):
    args = ctx.actions.args()
    args.add(command).add(ctx.outputs.out).add(tool).add_all(inputs).add_all(extra_args)
    ctx.actions.run(
        executable = ctx.executable._builder,
        arguments = [args],
        inputs = inputs,
        tools = [tool] + extra_tools,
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

def _kernel_impl(ctx):
    source = ctx.attr.source
    clang = ctx.attr.clang.label
    tools = ctx.attr.tools.label
    args = ctx.actions.args()
    args.add("kernel").add(ctx.outputs.out)
    args.add(source.label.workspace_root + "/" + source.label.package)
    args.add(clang.workspace_root + "/" + clang.package)
    args.add(tools.workspace_root + "/" + tools.package)
    args.add(ctx.file.openssl.path)
    args.add_all(ctx.files.configs)
    outputs = [ctx.outputs.out]
    if ctx.outputs.dtb:
        args.add("--dtb", ctx.outputs.dtb)
        outputs.append(ctx.outputs.dtb)
    ctx.actions.run(
        executable = ctx.executable._builder,
        arguments = [args],
        inputs = depset(ctx.files.configs, transitive = [source.files]),
        tools = depset([ctx.file.openssl], transitive = [ctx.attr.clang.files, ctx.attr.headers.files, ctx.attr.tools.files]),
        outputs = outputs,
        env = {
            "KBUILD_BUILD_HOST": "bazel",
            "KBUILD_BUILD_TIMESTAMP": "@" + ctx.attr.build_datetime,
            "KBUILD_BUILD_USER": "graphenebook",
            "KBUILD_BUILD_VERSION": "1",
            "LC_ALL": "C",
            "TZ": "UTC",
        },
        mnemonic = "GrapheneBookKernel",
        progress_message = "Compiling GrapheneOS ARM64 kernel for %{label}",
    )

_kernel = rule(
    implementation = _kernel_impl,
    attrs = _IMAGE_ATTRS | {
        "build_datetime": attr.string(mandatory = True),
        "configs": attr.label_list(allow_files = [".config"], allow_empty = False),
        "dtb": attr.output(),
        "source": attr.label(mandatory = True),
        "clang": attr.label(mandatory = True, cfg = "exec"),
        "headers": attr.label(mandatory = True, cfg = "exec"),
        "openssl": attr.label(mandatory = True, allow_single_file = True, cfg = "exec"),
        "tools": attr.label(mandatory = True, cfg = "exec"),
    },
)

def graphenebook_kernel(name, out, build_datetime, configs, source, dtb = None, desktop = False):
    """Cross-compile the ARM64 development kernel with the release's Android Clang."""
    clang = "@grapheneos//checkout/prebuilts/clang/host/linux-x86/clang-r596125"
    _kernel(
        name = name,
        out = out,
        build_datetime = build_datetime,
        configs = configs + (["desktop.config"] if desktop else []),
        dtb = dtb,
        source = source,
        clang = clang + ":glibc_binaries",
        headers = clang + ":glibc_includes",
        openssl = "@org_openssl_openssl//:gen_dir",
        tools = "@grapheneos//checkout/prebuilts/build-tools:linux-x86",
        **_LINUX
    )
    _image_test(name, "test/kernel_test.go", "small", [dtb] if dtb else [], image = out, args = ["-desktop"] if desktop else [])

def _initramfs_impl(ctx):
    manifest = ctx.actions.declare_file(ctx.label.name + ".list")
    files = """dir /dev 0755 0 0
nod /dev/console 0600 0 0 c 5 1
"""
    inputs = [manifest, ctx.file.init]
    archive = ctx.outputs.out
    images = {f.basename: f for f in ctx.files.android}
    if ctx.attr.android:
        archive = ctx.actions.declare_file(ctx.label.name + ".board.cpio")
        fstab = ctx.file.fstab or images["fstab.zenbook"]
        inputs.extend([fstab, ctx.file.init_rc])
        files += """dir /oem 0755 0 0
file /ramboot {} 0755 0 0
file /fstab.zenbook {} 0444 0 0
file /init.zenbook.rc {} 0444 0 0
""".format(ctx.file.init.path, fstab.path, ctx.file.init_rc.path)
        partitions = [f for f in images.values() if f.extension == "img" and f.basename != "ramdisk.img"]
        inputs.extend(partitions)
        for i, image in enumerate(partitions):
            files += "nod /dev/loop{0} 0600 0 0 b 7 {0}\n".format(i)
            files += "file /{} {} 0400 0 0\n".format(image.basename, image.path)
    else:
        files += """dir /sys 0755 0 0
dir /binder 0755 0 0
file /init {} 0755 0 0
""".format(ctx.file.init.path)
    ctx.actions.write(manifest, files)
    ctx.actions.run(
        executable = ctx.executable._cpio,
        arguments = ["-t", ctx.attr.build_datetime, "-o", archive.path, manifest.path],
        inputs = inputs,
        outputs = [archive],
        mnemonic = "GrapheneBookInitramfs",
    )
    if ctx.attr.android:
        parts = [archive, images["ramdisk.img"], ctx.file.bootconfig]
        ctx.actions.run(
            executable = ctx.executable._builder,
            arguments = ["ramdisk", ctx.outputs.out.path] + [f.path for f in parts],
            inputs = parts,
            outputs = [ctx.outputs.out],
            mnemonic = "GrapheneBookAndroidRamdisk",
        )

_initramfs = rule(
    implementation = _initramfs_impl,
    attrs = _IMAGE_ATTRS | {
        "android": attr.label(),
        "bootconfig": attr.label(allow_single_file = True),
        "build_datetime": attr.string(mandatory = True),
        "fstab": attr.label(allow_single_file = True),
        "init": attr.label(mandatory = True, allow_single_file = True),
        "init_rc": attr.label(allow_single_file = True),
        "_cpio": attr.label(default = ":gen_init_cpio", executable = True, cfg = "exec"),
    },
)

_MTOOLS = "//third_party/com_github_google_android_cuttlefish:mtools"

def _usb_impl(ctx):
    return _build_image(ctx, "usb", ctx.executable.mtools, [ctx.file.kernel, ctx.file.dtb, ctx.file.initramfs], {
        "SOURCE_DATE_EPOCH": ctx.attr.build_datetime,
        "TZ": "UTC",
    })

_usb = rule(
    implementation = _usb_impl,
    attrs = _IMAGE_ATTRS | {
        "build_datetime": attr.string(mandatory = True),
        "dtb": attr.label(mandatory = True, allow_single_file = True),
        "initramfs": attr.label(mandatory = True, allow_single_file = True),
        "kernel": attr.label(mandatory = True, allow_single_file = True),
        "mtools": attr.label(mandatory = True, executable = True, cfg = "exec"),
    },
)

def graphenebook_usb(name, build_datetime, dtb, init, kernel, android = None, fstab = None, bootconfig = None, desktop = False):
    """Package the EFI kernel and either diagnostic or Android userspace on removable media."""
    if bool(android) != bool(bootconfig):
        fail("Android USB boot requires android and bootconfig together")
    if desktop and (not android or fstab):
        fail("Desktop USB boot uses the Android product's vendor fstab")
    if not desktop and bool(android) != bool(fstab):
        fail("MiniDroid USB boot requires a standalone fstab")
    size, args, init_rc = "medium", [], None
    if desktop:
        size, args, init_rc = "enormous", ["-desktop"], "//projects/graphenebook/cmd/ramboot:init.desktop.rc"
    elif android:
        size, args, init_rc = "large", ["-android"], "//projects/graphenebook/cmd/ramboot:init.zenbook.rc"
    initramfs = name + "_initramfs"
    _initramfs(
        name = initramfs,
        out = initramfs + ".cpio",
        android = android,
        bootconfig = bootconfig,
        build_datetime = build_datetime,
        fstab = fstab,
        init = init,
        init_rc = init_rc,
        **_LINUX
    )
    _usb(
        name = name,
        out = name + ".img",
        build_datetime = build_datetime,
        dtb = dtb,
        initramfs = ":" + initramfs,
        kernel = kernel,
        mtools = _MTOOLS,
        **_LINUX
    )
    _image_test(name, "test/usb_test.go", size, [
        _MTOOLS,
        kernel,
        dtb,
        ":" + initramfs,
        "@grapheneos//:qemu_arm64",
        "@grapheneos//:edk2_arm64",
    ], args = args)

def _efi_impl(ctx):
    # Use the locked Android toolchain for both PE/COFF compilation and linking.
    tools = {f.basename: f for f in ctx.files._llvm}
    include = [h.dirname for h in ctx.files._headers if h.path.endswith("/Include/Uefi.h")][0]
    obj = ctx.actions.declare_file(ctx.label.name + ".obj")
    ctx.actions.run(
        executable = tools["clang-23"],
        tools = ctx.files._llvm,
        inputs = [ctx.file.src] + ctx.files._headers,
        outputs = [obj],
        arguments = [
            "--target=x86_64-pc-windows-msvc",
            "-ffreestanding",
            "-fshort-wchar",
            "-mno-red-zone",
            "-fno-stack-protector",
            "-nostdinc",
            "-Os",
            "-Wall",
            "-Werror",
            "-I" + include,
            "-I" + include + "/X64",
            "-c",
            ctx.file.src.path,
            "-o",
            obj.path,
        ],
        mnemonic = "GrapheneBookEFICompile",
    )
    ctx.actions.run(
        executable = tools["lld-link"],
        tools = ctx.files._llvm,
        inputs = [obj],
        outputs = [ctx.outputs.out],
        arguments = [
            "/subsystem:efi_application",
            "/entry:efi_main",
            "/nodefaultlib",
            "/timestamp:0",
            "/out:" + ctx.outputs.out.path,
            obj.path,
        ],
        mnemonic = "GrapheneBookEFILink",
    )

_efi = rule(
    implementation = _efi_impl,
    attrs = {
        "src": attr.label(allow_single_file = [".c"], mandatory = True),
        "out": attr.output(mandatory = True),
        "_headers": attr.label(default = "@grapheneos//:efi_headers"),
        "_llvm": attr.label(default = "@grapheneos//checkout/prebuilts/clang/host/linux-x86/clang-r614150:common_binaries", cfg = "exec"),
    },
)

def _esp_impl(ctx):
    return _build_image(ctx, "esp", ctx.executable.mtools, [ctx.file.bootloader, ctx.file.metadata] + ctx.files.entry, {
        "SOURCE_DATE_EPOCH": ctx.attr.build_datetime,
        "TZ": "UTC",
    })

_esp = rule(
    implementation = _esp_impl,
    attrs = _IMAGE_ATTRS | {
        "bootloader": attr.label(mandatory = True, allow_single_file = True),
        "entry": attr.label(allow_single_file = True),
        "metadata": attr.label(mandatory = True, allow_single_file = True),
        "build_datetime": attr.string(mandatory = True),
        "mtools": attr.label(mandatory = True, executable = True, cfg = "exec"),
    },
)

def _disk_impl(ctx):
    images = ctx.files.desktop
    if ctx.files.boot_slots:
        images = [img for img in images if img.basename != "boot.img"] + ctx.files.boot_slots
    return _build_image(ctx, "disk", ctx.executable._simg2img, [ctx.file.esp] + images)

_disk = rule(
    implementation = _disk_impl,
    attrs = _IMAGE_ATTRS | {
        "esp": attr.label(mandatory = True, allow_single_file = True),
        "desktop": attr.label(mandatory = True),
        "boot_slots": attr.label_list(),
        "_simg2img": attr.label(default = "//third_party/com_github_google_android_cuttlefish:simg2img", executable = True, cfg = "exec"),
    },
)

def _image_test(name, src, size, inputs, image = None, args = []):
    data = [image or (":" + name)] + inputs
    go_test(
        name = name + "_test",
        size = size,
        srcs = [src],
        args = args + _rootpaths(data),
        data = data,
        rundir = ".",
        **_LINUX
    )

def graphenebook_esp(name, out, build_datetime, entry_src = None):
    """Format the EFI partition and check its contents against the pinned bootloader."""
    bootloader = "@grapheneos//:gbl_x86_64"
    metadata = "@grapheneos//:gbl_info"
    entry = None
    if entry_src:
        _efi(name = name + "_loader", src = entry_src, out = name + ".efi", **_LINUX)
        entry = ":" + name + "_loader"
    _esp(
        name = name,
        out = out,
        bootloader = bootloader,
        entry = entry,
        metadata = metadata,
        build_datetime = build_datetime,
        mtools = _MTOOLS,
        **_LINUX
    )
    _image_test(name, "test/esp_test.go", "small", [_MTOOLS, bootloader, metadata] + ([entry] if entry else []))

def _dev_binary(name, args, data, out = None):
    native_binary(
        name = name,
        src = "//projects/graphenebook/tools/dev",
        out = out or name,
        args = args,
        data = data,
        **_LINUX
    )

def graphenebook_dev(name, host, cvd, desktop):
    """Pass the Cuttlefish tools and images before the user's launcher arguments."""
    data = [
        host,
        cvd,
        "//third_party/com_github_google_android_cuttlefish:cf_vhost_user_input",
        "//third_party/com_github_google_android_cuttlefish:cvdalloc",
        desktop,
    ]
    _dev_binary(
        name = name,
        out = name + "_/" + name,
        args = _rootpaths(data) + ["--"],
        data = data,
    )

# PCI device numbers in the signed bootconfig must match QEMU's virtio devices.
_QEMU_SLOTS = ["05", "06"]

_AVBTOOL = "@grapheneos//:avbtool"
_OPENSSL = "@grapheneos//checkout/prebuilts/build-tools:openssl"
_TEST_KEY = "@grapheneos//:avb_test_key"
_TEST_PUBKEY = "@grapheneos//:avb_test_pubkey"

_SIGNED_ATTRS = _IMAGE_ATTRS | {
    "_avbtool": attr.label(default = _AVBTOOL, executable = True, cfg = "exec"),
    "_openssl": attr.label(default = _OPENSSL, executable = True, cfg = "exec"),
    "_key": attr.label(default = _TEST_KEY, allow_single_file = True),
}

def _signed_image(ctx, command, inputs, extra_args = []):
    return _build_image(
        ctx,
        command,
        ctx.executable._avbtool,
        [ctx.file._key] + inputs,
        env = {"PATH": ctx.executable._openssl.dirname + ":/usr/bin:/bin"},
        extra_tools = [ctx.executable._openssl],
        extra_args = extra_args,
    )

def _desktop_boot(images):
    boot = [img for img in images if img.basename == "boot.img"]
    if len(boot) != 1:
        fail("expected one desktop boot.img")
    return boot[0]

def _pc_boot_impl(ctx):
    boot = _desktop_boot(ctx.files.desktop)
    return _signed_image(ctx, "pcboot", [boot, ctx.file.bootconfig], [ctx.attr.partition])

_pc_boot = rule(
    implementation = _pc_boot_impl,
    attrs = _SIGNED_ATTRS | {
        "desktop": attr.label(mandatory = True),
        "bootconfig": attr.label(mandatory = True, allow_single_file = True),
        "partition": attr.string(mandatory = True, values = ["boot_a", "boot_b"]),
    },
)

def graphenebook_disk(name, out, esp, desktop, bootconfig = None):
    """Assemble the desktop disk, optionally signing a PC boot image per GPT slot."""
    slots = []
    if bootconfig:
        for partition in ["boot_a", "boot_b"]:
            target = name + "_" + partition
            _pc_boot(
                name = target,
                out = name + "/" + partition + ".img",
                desktop = desktop,
                bootconfig = bootconfig,
                partition = partition,
                **_LINUX
            )
            _image_test(target, "test/serial_boot_test.go", "small", [_AVBTOOL, _OPENSSL, _TEST_KEY, desktop])
            slots.append(":" + target)
    _disk(name = name, out = out, esp = esp, desktop = desktop, boot_slots = slots, **_LINUX)
    _image_test(name, "test/disk_test.go", "large", [esp, desktop] + slots + ([bootconfig] if bootconfig else []))

def _serial_desktop_impl(ctx):
    images = ctx.files.desktop
    boot = _desktop_boot(images)
    _signed_image(ctx, "serial", [boot])
    return [DefaultInfo(files = depset([ctx.outputs.out if img == boot else img for img in images]))]

_serial_desktop = rule(
    implementation = _serial_desktop_impl,
    attrs = _SIGNED_ATTRS | {"desktop": attr.label(mandatory = True)},
)

def graphenebook_serial_desktop(name, out, desktop):
    """Replace only the boot image and verify its payload and AVB signature."""
    _serial_desktop(name = name, out = out, desktop = desktop, **_LINUX)
    _image_test(name, "test/serial_boot_test.go", "small", [_AVBTOOL, _OPENSSL, _TEST_KEY, desktop], image = ":" + out)

def _persistent_impl(ctx):
    return _signed_image(ctx, "persistent", [ctx.file._pubkey, ctx.file.bootconfig], _QEMU_SLOTS)

_persistent_disk = rule(
    implementation = _persistent_impl,
    attrs = _SIGNED_ATTRS | {
        "bootconfig": attr.label(mandatory = True, allow_single_file = True),
        "_pubkey": attr.label(default = _TEST_PUBKEY, allow_single_file = True),
    },
)

def graphenebook_persistent_disk(name, out, bootconfig):
    """Build and verify the companion GPT without depending on the OS disk."""
    _persistent_disk(name = name, out = out, bootconfig = bootconfig, **_LINUX)
    _image_test(name, "test/persistent_disk_test.go", "small", [_AVBTOOL, _OPENSSL, _TEST_KEY, _TEST_PUBKEY])

def graphenebook_qemu(name, firmware, disk, persistent_disk):
    """Attach the firmware and both raw images to a disposable QEMU guest."""
    data = [firmware, disk, persistent_disk, "@grapheneos//:qemu_rutabaga"]
    _dev_binary(
        name = name,
        args = ["qemu"] + _rootpaths(data) + _QEMU_SLOTS,
        data = data + ["@grapheneos//:qemu_gfxstream"],
    )

def graphenebook_qemu_pc(name, firmware, variables, disk = None):
    """Boot the Q35 PC as a firmware probe or with a complete Android NVMe disk."""
    data = [firmware, variables]
    if disk:
        data.extend([disk, "@grapheneos//:qemu_rutabaga"])
        _dev_binary(
            name = name,
            args = ["qemu-pc-android"] + _rootpaths(data),
            data = data + ["@grapheneos//:qemu_gfxstream"],
        )
        return
    _dev_binary(name = name, args = ["qemu-pc"] + _rootpaths(data), data = data)
