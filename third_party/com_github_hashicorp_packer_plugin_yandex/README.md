---
title: Yandex Cloud Packer plugin
description: Packer builder for Yandex Compute Cloud images
---

The Packer Bzlmod extension verifies the publisher's Linux x86-64 and ARM64
archives. The `:plugin` target selects the archive for the target platform.
[Release checksums](https://github.com/hashicorp/packer-plugin-yandex/releases/download/v1.1.3/packer-plugin-yandex_v1.1.3_SHA256SUMS).

From the repository root, build and install the pinned plugin into a local
directory. Keep `PACKER_PLUGIN_PATH` set when running Packer with your template.

```sh
plugin_target=//third_party/com_github_hashicorp_packer_plugin_yandex:plugin
bazel build "$plugin_target"
plugin_path=$(bazel cquery --output=files "$plugin_target")
execution_root=$(bazel info execution_root)
export PACKER_PLUGIN_PATH="$PWD/out/packer/plugins"
mkdir -p "$PACKER_PLUGIN_PATH"
bazel run //third_party/com_hashicorp_packer:packer -- \
  plugins install --path "$execution_root/$plugin_path" github.com/hashicorp/yandex
```

Declare the plugin in your Packer template using its source address.

```hcl
packer {
  required_plugins {
    yandex = {
      source  = "github.com/hashicorp/yandex"
      version = "= 1.1.3"
    }
  }
}
```

[Upstream documentation](https://developer.hashicorp.com/packer/integrations/hashicorp/yandex).
