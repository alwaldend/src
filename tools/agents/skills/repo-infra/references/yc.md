# Yandex Cloud CLI

Use `bazel run //tools/yc -- version` for a credential-free check. For
read-only diagnostics, find the owning component's `infra_yc_auth` and
`al_config` in its BUILD file. Confirm the AppRole, folder and IAM key
reference match the request. Use the existing component runner if present.

When adding a runner, keep the existing Terraform labels and add a dedicated
`"yc": "main"` label only to the intended `infra_yc_auth` call. Keep that
injector in the component's `:al` configuration. Select it with
`al_binary_run` from `//projects/al:defs.bzl` so backend and bucket
credentials stay out of the command.

```starlark
al_binary_run(
    name = "yc",
    args = [
        "$(rootpath //tools/yc:service_account)",
        "$(rootpath //tools/yc)",
    ],
    configs = [":al"],
    data = ["//tools/yc", "//tools/yc:service_account"],
    plugin_labels = {"yc": "main"},
)
```

AL supplies `YC_SERVICE_ACCOUNT_KEY_FILE`, `YC_CLOUD_ID` and `YC_FOLDER_ID`.
The CLI needs a [service account profile](https://yandex.cloud/en/docs/cli/operations/authentication/service-account).
The helper imports the temporary key into a private home, sets both IDs
and removes the profile on exit. Never print keys, tokens or configuration
dumps, use a personal profile as a fallback, or run `yc init` on the host.

Replace the example package with the owner. Check the selected folder before
querying resources within the account's permissions.

```sh
bazel run //infra/example:yc -- config get folder-id
bazel run //infra/example:yc -- compute instance list --format json
```

Limit output to the fields needed for diagnosis. Make infrastructure changes
through the authorized declarative workflow.
