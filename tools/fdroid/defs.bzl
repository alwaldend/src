"""Assemble a signed F-Droid repository from project-owned app targets."""

load("//projects/al:defs.bzl", "al_binary_run")

def fdroid_repository(name, apps, config, configs, icon):
    """Declare a repository signer with its app metadata targets and AL configuration."""
    al_binary_run(
        name = name,
        args = [
            "$(rootpath //tools/fdroid:fdroid_wrapper)",
            "sign-repository",
            "--config=$(rootpath {})".format(config),
            "--icon=$(rootpath {})".format(icon),
            "--jarsigner=$(rootpath //tools/java:jarsigner)",
        ] + ["--metadata=$(rootpath {})".format(app) for app in apps],
        configs = configs,
        data = [config, icon, "//tools/fdroid:fdroid_wrapper", "//tools/java:jarsigner"] + apps,
        plugin_labels = {"fdroid": "sign"},
    )
