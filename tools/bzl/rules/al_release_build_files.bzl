"""Prepare package declarations for standalone ruleset archives."""

load("@bazel_skylib//rules:expand_template.bzl", "expand_template")
load("@rules_pkg//pkg:mappings.bzl", "pkg_files", "strip_prefix")

def al_release_build_files(name, packages):
    """Package BUILD files after removing enclosing repository references.

    Args:
        name: Target exposing the build metadata to pkg_tar.
        packages: Package paths relative to this ruleset's root.
    """
    owner = "//" + native.package_name()
    files = []
    for package_path in packages:
        target = name + "_" + package_path.replace("/", "_")
        expand_template(
            name = target,
            out = "standalone/" + package_path + "/BUILD.bazel",
            substitutions = {
                'package(transitive_visibility = "//tools:transitive_consumers")': "",
                '    transitive_visibility = "//tools:transitive_consumers",': "",
                owner + ":__pkg__": "//:__pkg__",
            },
            template = owner + "/" + package_path + ":BUILD.bazel",
        )
        files.append(":" + target)
    pkg_files(
        name = name,
        srcs = files,
        strip_prefix = strip_prefix.from_pkg("standalone"),
    )
