"""Declare a cluster once for provisioning and sequential Talos patch upgrades."""

load("//projects/al:defs.bzl", "al_binary_run")
load(":defs.bzl", "TalosInstallerInfo")

_ClusterInfo = provider(doc = "Ordered node groups and files shared with provisioning.", fields = {
    "name": "Talos client context.",
    "endpoints": "Talos management endpoints.",
    "control_planes": "Ordered control-plane member IDs.",
    "workers": "Ordered worker member IDs.",
    "ca": "Optional private registry CA.",
})

def _cluster_impl(ctx):
    if not ctx.attr.cluster_name or "" in ctx.attr.endpoints or not ctx.attr.kubernetes_endpoint:
        fail("cluster name and API endpoints must be nonempty")
    roles = {}
    for role, names in [("controlplane", ctx.attr.control_planes), ("worker", ctx.attr.workers)]:
        for name in names:
            if not name or name in roles:
                fail("expected unique, nonempty node names, got %r" % name)
            roles[name] = role
    machines = ctx.actions.declare_file(ctx.label.name + ".json")
    ctx.actions.write(machines, json.encode({
        "name": ctx.attr.cluster_name,
        "machineTypes": roles,
        "kubernetesEndpoint": ctx.attr.kubernetes_endpoint,
    }) + "\n")
    ca = ctx.file.registry_ca
    return [
        DefaultInfo(files = depset([machines] + ([ca] if ca else []))),
        _ClusterInfo(
            name = ctx.attr.cluster_name,
            endpoints = ctx.attr.endpoints,
            control_planes = ctx.attr.control_planes,
            workers = ctx.attr.workers,
            ca = ca,
        ),
    ]

talos_cluster = rule(
    implementation = _cluster_impl,
    doc = "Export public cluster settings and optional registry CA.",
    attrs = {
        "cluster_name": attr.string(mandatory = True, doc = "Talos cluster name and client context."),
        "endpoints": attr.string_list(mandatory = True, allow_empty = False, doc = "Talos API endpoints. The first is the discovery node."),
        "kubernetes_endpoint": attr.string(mandatory = True, doc = "Kubernetes API URL for provisioning and workloads."),
        "control_planes": attr.string_list(mandatory = True, allow_empty = False, doc = "Ordered control-plane Talos member IDs."),
        "workers": attr.string_list(doc = "Ordered worker Talos member IDs."),
        "registry_ca": attr.label(allow_single_file = True, doc = "Optional CA for the installer registry."),
    },
)

def _upgrade_inputs_impl(ctx):
    cluster = ctx.attr.cluster[_ClusterInfo]
    installer = ctx.attr.installer[TalosInstallerInfo]
    config = ctx.actions.declare_file(ctx.label.name + ".json")
    ctx.actions.write(config, json.encode({
        "clusterName": cluster.name,
        "endpoints": cluster.endpoints,
        "controlPlanes": cluster.control_planes,
        "workers": cluster.workers,
        "ca": cluster.ca.short_path if cluster.ca else "",
        "inventory": installer.inventory.short_path,
        "extensions": installer.extensions,
    }) + "\n")
    files = [config, installer.inventory] + ([cluster.ca] if cluster.ca else [])
    return [DefaultInfo(files = depset([config]), runfiles = ctx.runfiles(files = files))]

_upgrade_inputs = rule(
    implementation = _upgrade_inputs_impl,
    attrs = {
        "cluster": attr.label(mandatory = True, providers = [_ClusterInfo]),
        "installer": attr.label(mandatory = True, providers = [TalosInstallerInfo]),
    },
)

def talos_upgrade(name, cluster, installer, configs, visibility = None):
    """Package a read-only check and an explicit --apply operation.

    Args:
        name: Runnable target name.
        cluster: A talos_cluster declaration.
        installer: A talos_image with a publication inventory.
        configs: AL configurations providing the selected cluster credentials.
        visibility: Visibility of the runnable target.
    """
    if not configs:
        fail("supply the selected cluster's AL credentials configuration")
    inputs = name + "_inputs"
    _upgrade_inputs(
        name = inputs,
        cluster = cluster,
        installer = installer,
        visibility = ["//visibility:private"],
    )
    data = [Label("//tools/talos/cmd/talos_upgrade"), ":" + inputs, Label("//tools/talosctl"), Label("//third_party/land_oras_oras:oras")]
    al_binary_run(
        name = name,
        args = ["$(rootpath %s)" % label for label in data],
        data = data,
        configs = configs,
        plugin_labels = {"talos": "client"},
        visibility = visibility,
    )
