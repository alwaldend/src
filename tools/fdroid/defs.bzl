"""Assemble a signed F-Droid repository from project-owned app targets."""

load("//projects/al:defs.bzl", "al_binary_run")

def fdroid_repository(name, apps, config, configs, icon, transit_path):
    """Declare a repository signer with its app metadata targets and AL configuration."""
    al_binary_run(
        name = name,
        args = [
            "$(rootpath //tools/fdroid:fdroid_wrapper)",
            "sign-repository",
            "--config=$(rootpath {})".format(config),
            "--icon=$(rootpath {})".format(icon),
            "--java=$(rootpath //tools/java:java)",
            "--index-signer=$(rootpath //tools/fdroid/internal/index_signer:index_signer_deploy.jar)",
            "--vault=$(rootpath //tools/vault)",
            "--transit-path=" + transit_path,
        ] + ["--metadata=$(rootpath {})".format(app) for app in apps],
        configs = configs,
        data = [
            config,
            icon,
            "//tools/fdroid:fdroid_wrapper",
            "//tools/fdroid/internal/index_signer:index_signer_deploy.jar",
            "//tools/java:java",
            "//tools/vault",
        ] + apps,
        plugin_labels = {
            "fdroid": "sign",
            "vault_env": "default_default",
        },
    )
