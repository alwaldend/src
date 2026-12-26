"""Map Helm sources and dependencies and package first-party charts."""

load("@bazel_skylib//lib:paths.bzl", "paths")
load("@rules_pkg//pkg:mappings.bzl", "pkg_filegroup", "pkg_files", "strip_prefix")
load("@rules_pkg//pkg:providers.bzl", "PackageFilegroupInfo", "PackageFilesInfo")
load("@rules_pkg//pkg:tar.bzl", "pkg_tar")
load(":al_helm_chart_info.bzl", "AlHelmChartInfo")

def _impl(ctx):
    if not ctx.attr.source and not ctx.attr.package and not ctx.attr.deps:
        fail("missing `source`, `package` or `deps`")

    source = None
    files = []
    files_info = PackageFilesInfo(
        attributes = {},
        dest_src_map = {},
    )

    if ctx.attr.source:
        source = ctx.attr.source[PackageFilegroupInfo]
        for info, _ in source.pkg_files:
            files.extend(info.dest_src_map.values())
            files_info.dest_src_map.update(info.dest_src_map)
            files_info.attributes.update(info.attributes)
    elif ctx.attr.package:
        files.append(ctx.file.package)

    for dep in ctx.attr.deps:
        archive = dep[AlHelmChartInfo].package
        if not archive:
            fail("Helm dependency {} must provide a packaged chart".format(dep.label))
        path = "charts/" + archive.basename
        if path in files_info.dest_src_map:
            fail("duplicate Helm dependency path: " + path)
        files_info.dest_src_map[path] = archive
        files.append(archive)

    default_info = DefaultInfo(files = depset(files))
    al_helm_chart_info = AlHelmChartInfo(
        source = source,
        deps = depset(ctx.attr.deps),
        package = ctx.file.package,
        files_info = files_info,
    )
    return [default_info, al_helm_chart_info, files_info]

al_helm_chart = rule(
    implementation = _impl,
    doc = "Expose a packaged chart or map chart sources and packaged dependencies.",
    provides = [AlHelmChartInfo],
    attrs = {
        "deps": attr.label_list(
            default = [],
            providers = [AlHelmChartInfo],
            doc = "Helm chart deps",
        ),
        "source": attr.label(
            providers = [PackageFilegroupInfo],
            doc = "Helm chart source",
        ),
        "package": attr.label(
            allow_single_file = [".tgz"],
            doc = "Helm chart package",
        ),
    },
)

def al_helm_chart_source(name, chart_dir, deps = [], visibility = None):
    """Expose the files of a local chart and their paths relative to its root.

    Args:
        name: Chart target.
        chart_dir: Package-relative chart directory.
        deps: Packaged chart targets to map under charts/ for archive assembly.
        visibility: Visibility of the chart target.
    """
    pkg_files(
        name = name + "_files",
        srcs = native.glob([chart_dir + "/**"]),
        strip_prefix = strip_prefix.from_pkg(chart_dir),
        visibility = ["//visibility:private"],
    )
    pkg_filegroup(
        name = name + "_group",
        srcs = [":" + name + "_files"],
        visibility = ["//visibility:private"],
    )
    al_helm_chart(
        name = name,
        source = ":" + name + "_group",
        deps = deps,
        visibility = visibility,
    )

def al_helm_chart_package(name, chart_dir, chart_name, deps = [], visibility = None):
    """Build a single .tgz usable both by Helm and as another chart's dependency.

    Args:
        name: Chart target.
        chart_dir: Package-relative chart directory. Its basename names the .tgz.
        chart_name: Archive root matching the name in Chart.yaml.
        deps: Packaged chart targets to bundle under charts/.
        visibility: Visibility of the packaged chart.
    """
    al_helm_chart_source(
        name = name + "_source",
        chart_dir = chart_dir,
        deps = deps,
        visibility = ["//visibility:private"],
    )
    pkg_tar(
        name = name + "_tar",
        srcs = [":" + name + "_source"],
        out = paths.basename(chart_dir) + ".tgz",
        extension = "tar.gz",
        package_dir = chart_name,
        visibility = ["//visibility:private"],
    )
    al_helm_chart(
        name = name,
        package = ":" + name + "_tar",
        visibility = visibility,
    )
