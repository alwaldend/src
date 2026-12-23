---
title: Blender rental
description: Rent a GPU, render with Cycles over SSH and release the instance
---

## Rent

Complete the [Vault setup](../approle/README.md) and register your public
key with the [Vast.ai account](../../vastai/tf/README.md). Terraform reads
the Docker Hub tag from the [image release](../image/images.json). The
team API key stays on the machine running Terraform.

The [shared offer policy](../../../projects/tf_modules/vastai_offer/README.md)
prioritizes hourly price and requires at least 32 GiB of VRAM. The USD 1/hour
ceiling includes 100 GB of disk. Transfer costs and duration are separate.

```sh
bazel run //infra/blender/tf_setup:tf.plan
bazel run //infra/blender/tf_setup:tf.rent
bazel run //infra/blender/tf_setup:tf.output
```

Review the interactive plan before accepting charges. Terraform waits for
the public IP and mapped SSH port. The SSH daemon may need more time to start.
If the wait times out, check the existing rental before retrying. It can
still incur charges.

## Render

Set `host` and `port` to the `ssh_host` and `ssh_port` outputs. Verify the
host key independently on first connection. From a directory containing
`scene/scene.blend` and its relative assets, render frame 1 on an OptiX GPU.

```sh
ssh -p "$port" "root@$host" /opt/blender/blender --version
scp -P "$port" -r scene "root@$host:/root/"
ssh -p "$port" "root@$host" '/opt/blender/blender -b /root/scene/scene.blend -E CYCLES -o //frame_#### -F PNG -f 1 -- --cycles-device OPTIX'
scp -P "$port" "root@$host:/root/scene/frame_0001.png" .
```

## Release

Check the downloaded frame before releasing the instance. Release discards
the rental disk and all remaining files.

```sh
bazel run //infra/blender/tf_setup:tf.release
```
