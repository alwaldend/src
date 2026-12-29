"""Adapt desktop OCI layouts to the Talos image cache."""

load("@aspect_bazel_lib//lib:yq.bzl", "yq")

def desktop_image_reference(container):
    """Read the repository and tag from the selected development container."""
    yq(
        name = "reference",
        srcs = ["//projects/kubernetes_desktop/kustomize/dev:%s.yaml" % container],
        outs = ["reference.txt"],
        expression = """explode(.) | .. | select(has("containers")) | .containers[] | select(.name == "%s") | .image""" % container,
        tags = ["manual"],
        visibility = [
            "//projects/kubernetes_desktop/images:__pkg__",
            "//projects/kubernetes_desktop/internal/talos:__pkg__",
        ],
    )

def _desktop_image_cache_impl(ctx):
    cache = ctx.actions.declare_directory(ctx.label.name)
    args = ctx.actions.args()
    args.add(cache.path)
    if len(ctx.attr.images) != len(ctx.files.references):
        fail("expected one reference per image")
    layers = []
    for image, reference in zip(ctx.attr.images, ctx.files.references):
        layout = image[DefaultInfo].files.to_list()
        if len(layout) != 1 or not layout[0].is_directory:
            fail("expected one OCI layout from %s" % image.label)
        args.add(layout[0].path)
        args.add(reference)

        # rules_oci can symlink blobs to transitive layers outside the layout.
        layers.append(image[DefaultInfo].default_runfiles.files)

    ctx.actions.run(
        executable = ctx.executable._tool,
        arguments = [args],
        inputs = depset(ctx.files.images + ctx.files.references, transitive = layers),
        outputs = [cache],
        execution_requirements = {"block-network": "1"},
        mnemonic = "TalosImageCache",
    )
    return [DefaultInfo(files = depset([cache]), runfiles = ctx.runfiles(files = [cache]))]

desktop_image_cache = rule(
    implementation = _desktop_image_cache_impl,
    doc = "Prepare the local Talos image registry and Kustomize digest pins.",
    attrs = {
        "images": attr.label_list(mandatory = True, allow_empty = False),
        "references": attr.label_list(mandatory = True, allow_empty = False),
        "_tool": attr.label(
            default = "//projects/kubernetes_desktop/cmd/cache",
            cfg = "exec",
            executable = True,
        ),
    },
)
