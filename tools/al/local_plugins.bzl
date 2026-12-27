"""Pair source-backed AL plugin declarations with their command bindings."""

load("//projects/al:defs.bzl", "al_plugin_config")
load("//tools/local_tools:defs.bzl", "local_tools_binary")

def al_local_plugin(name, executable, **kwargs):
    """Keep the original plugin for composition and provide a cacheable command variant."""
    local_tools_binary(
        name = name + "_bin",
        src = executable,
        install = "install_" + name,
    )
    al_plugin_config(name = name, executable = executable, **kwargs)
    al_plugin_config(
        name = name + ".local",
        config_name = name,
        executable = ":" + name + "_bin",
        **kwargs
    )
