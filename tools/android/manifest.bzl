"""Stamp the Android manifest before the APK is built."""

load("@bazel_lib//lib:stamping.bzl", "STAMP_ATTRS", "maybe_stamp")

def _manifest_impl(ctx):
    output = ctx.actions.declare_file(ctx.label.name + "/AndroidManifest.xml")
    stamp = maybe_stamp(ctx)
    inputs = [ctx.file.manifest]
    args = ctx.actions.args()
    args.add("--manifest", ctx.file.manifest)
    args.add("--output", output)
    if stamp:
        inputs.append(stamp.stable_status_file)
        args.add("--workspace-status", stamp.stable_status_file)
    ctx.actions.run(
        executable = ctx.executable._tool,
        inputs = inputs,
        outputs = [output],
        arguments = [args],
        mnemonic = "StampAndroidManifest",
    )
    return [DefaultInfo(files = depset([output]))]

android_release_manifest = rule(
    implementation = _manifest_impl,
    attrs = {
        "manifest": attr.label(allow_single_file = [".xml"], mandatory = True),
        "_tool": attr.label(
            default = Label("//tools/android/cmd/stamp_manifest"),
            executable = True,
            cfg = "exec",
        ),
    } | STAMP_ATTRS,
)
