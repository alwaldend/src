"""Executable publication rules for the Images definitions."""

load("@aspect_bazel_lib//lib:jq.bzl", "jq")
load("@bazel_skylib//lib:shell.bzl", "shell")
load("//infra/images/yc:config.bzl", "IMAGE_BUCKET")
load("//projects/al:defs.bzl", "AlConfigInfo")

visibility(["//infra/blender/image", "//infra/comfyui/image", "//infra/images/defs/...", "//infra/llama/image"])

def _runtime(publisher, client):
    return {
        "config": attr.label(mandatory = True, providers = [AlConfigInfo], doc = "AL configuration for the publication destination."),
        "_al": attr.label(default = "//projects/al/cmd/al", executable = True, cfg = "target"),
        "_client": attr.label(default = client, executable = True, cfg = "target"),
        "_publisher": attr.label(default = publisher, executable = True, cfg = "target"),
    }

def _publish(ctx, source, selector, arguments, extra_files = []):
    config = ctx.attr.config[AlConfigInfo].config
    command = [
        ctx.executable._al.short_path,
        "run",
        "--config",
        config.short_path,
        "--plugin_label",
        selector,
        "--",
        ctx.executable._publisher.short_path,
    ] + arguments
    launcher = ctx.actions.declare_file(ctx.label.name)
    ctx.actions.write(
        output = launcher,
        is_executable = True,
        content = """#!/bin/sh
set -eu
cd "${{RUNFILES_DIR:-$0.runfiles}}"
export RUNFILES_DIR="$PWD"
cd {workspace}
exec {command} "$@"
""".format(
            workspace = shell.quote(ctx.workspace_name),
            command = " ".join([shell.quote(arg) for arg in command]),
        ),
    )
    runfiles = ctx.runfiles(files = [
        source,
        config,
        ctx.executable._al,
        ctx.executable._client,
        ctx.executable._publisher,
    ] + extra_files).merge_all([
        dep[DefaultInfo].default_runfiles
        for dep in [ctx.attr._al, ctx.attr._client, ctx.attr.config, ctx.attr._publisher]
    ])
    return [DefaultInfo(executable = launcher, runfiles = runfiles)]

def _yc_publish_impl(ctx):
    if not ctx.attr.family.strip():
        fail("The image family must not be empty", attr = "family")
    return _publish(ctx, ctx.file.disk, "publish=yc", [
        "--aws=" + ctx.executable._client.short_path,
        "--disk=" + ctx.file.disk.short_path,
        "--family=" + ctx.attr.family,
        "--bucket=" + IMAGE_BUCKET,
        "--prefix=images",
    ])

images_yc_publish = rule(
    implementation = _yc_publish_impl,
    executable = True,
    doc = "Upload a prepared disk to the private Images bucket and register it in Compute Cloud.",
    attrs = _runtime("//tools/yc_image", "//tools/aws") | {
        "disk": attr.label(mandatory = True, allow_single_file = True, doc = "Prepared disk image."),
        "family": attr.string(mandatory = True, doc = "Compute Cloud image family."),
    },
)

def _oci_publish_impl(ctx):
    layout = ctx.file.layout
    source = ["--layout", layout.short_path] if layout else ["--pull"]
    dockerhub = ctx.attr.dockerhub
    if dockerhub and not layout:
        fail("Docker Hub publication requires a local layout")
    selector = "publish=dockerhub" if dockerhub else "forgejo"
    flags = ["--dockerhub"] if dockerhub else []
    return _publish(ctx, ctx.file.inventory, selector, ["push"] + flags + source + [
        "--owner",
        "alwaldend",
        "--inventory",
        ctx.file.inventory.short_path,
        "--oras",
        ctx.executable._client.short_path,
    ], extra_files = [layout] if layout else [])

images_oci_publish = rule(
    implementation = _oci_publish_impl,
    executable = True,
    doc = "Stage the pinned OCI indexes and publish them after digest verification.",
    attrs = _runtime("//tools/artifact_mirror", "//third_party/land_oras_oras:oras") | {
        "dockerhub": attr.bool(doc = "Publish local layouts to Docker Hub with the Images writer."),
        "layout": attr.label(allow_single_file = True, doc = "OCI layout containing the pinned manifest, replacing the upstream pull."),
        "inventory": attr.label(mandatory = True, allow_single_file = [".json"], doc = "OCI image inventory."),
    },
)

def images_local_publish(name, release, layout):
    """Bind the release tags to the layout before selecting a registry."""
    inventory = name + "_inventory"
    jq(
        name = inventory,
        srcs = [release],
        data = [layout],
        args = ["--slurpfile", "index", "$(location %s)/index.json" % layout],
        expand_args = True,
        filter = """
            if ($index[0].manifests | length) != 1 then
                error("expected one manifest in the release layout")
            else
                {images: [{tags: .tags, digest: $index[0].manifests[0].digest}]}
            end
        """,
        tags = ["manual"],
    )
    images_oci_publish(
        name = name,
        config = "//infra/images/forgejo:al",
        inventory = ":" + inventory,
        layout = layout,
        tags = ["manual"],
    )
    images_oci_publish(
        name = name + "_dockerhub",
        config = "//infra/images:dockerhub",
        dockerhub = True,
        inventory = ":" + inventory,
        layout = layout,
        tags = ["manual"],
    )
