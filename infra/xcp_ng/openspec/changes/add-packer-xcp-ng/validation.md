# Validation

On Linux x86-64, the Bazel Packer target reported version 1.16.3. The plugin
target resolved to an executable that reported version 0.12.0 and listed
the `iso` and `xva` builders when invoked with `describe`.

```sh
bazel run //third_party/com_hashicorp_packer:packer -- version
plugin_path=$(bazel cquery --output=files //third_party/com_github_vatesfr_packer_plugin_xenserver:plugin)
execution_root=$(bazel info execution_root)
"$execution_root/$plugin_path" describe
```

Both ARM64 archives use publisher checksums. Runtime verification was performed
on x86-64.
