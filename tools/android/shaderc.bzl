"""Compile the NDK's combined Shaderc static library independently of consumers."""

def _shaderc_impl(ctx):
    archive = ctx.actions.declare_file(ctx.label.name + "/libshaderc.a")
    ctx.actions.run_shell(
        inputs = depset([ctx.file._ndk_build], transitive = [ctx.attr._ndk_files[DefaultInfo].files]),
        outputs = [archive],
        arguments = [ctx.file._ndk_build.path, archive.path, ctx.attr.abi, str(ctx.attr.api_level)],
        command = """
set -eu
ndk="$PWD/${1%/*}"
out="$PWD/$2"
work=$(mktemp -d "$out.XXXXXX")
trap 'rm -rf "$work"' EXIT
cd "$work"
"$ndk/ndk-build" -j8 NDK_PROJECT_PATH=null \\
    APP_BUILD_SCRIPT="$ndk/sources/third_party/shaderc/Android.mk" \\
    APP_ABI="$3" APP_PLATFORM="android-$4" APP_STL=c++_static \\
    NDK_OUT="$work/obj" NDK_LIBS_OUT="$work/libs" libshaderc_combined
mv "$work/libs/c++_static/$3/libshaderc.a" "$out"
""",
        env = {"PATH": "/usr/bin:/bin"},
        mnemonic = "BuildAndroidShaderc",
        execution_requirements = {"no-remote": "1"},
    )
    return [DefaultInfo(files = depset([archive]))]

android_shaderc = rule(
    implementation = _shaderc_impl,
    attrs = {
        "abi": attr.string(mandatory = True, values = ["arm64-v8a", "armeabi-v7a", "x86", "x86_64"]),
        "api_level": attr.int(mandatory = True),
        "_ndk_build": attr.label(default = "@androidndk//:ndk/ndk-build", allow_single_file = True),
        "_ndk_files": attr.label(default = "@androidndk//:ndk_build_files"),
    },
)
