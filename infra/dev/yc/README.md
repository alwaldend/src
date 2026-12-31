---
title: Temporary Android build VM
description: Opt-in preemptible Yandex Cloud host for manual builds
---

This root defaults to **no resources**. Enabling it requests one x86-64
Fedora 43 VM for cross-compiling ARM64 Android. It uses
[AMD Zen 4](https://yandex.cloud/en/docs/compute/concepts/performance-levels)
(`standard-v4a`) with 96 vCPUs at 100%, 192 GiB RAM and one 900 GiB network SSD
by default. The developer supplies the source and build tools. This host
has no CI registration, service DNS or deployment inventory entry.

## Before renting

The [dev AppRole](../../vault/approles/src_infra_dev/README.md) needs its
IAM key read and the [org1 folder](../../yandex_cloud/org1/tf/README.md)
must already exist. AL supplies the folder credentials to Terraform and the
diagnostic CLI. The guest receives neither the key nor a service account.
The Vault backend uses `src_infra_dev/tf_backend/yc`, independent of secure1 and DNS.
Check [zonal quotas](https://yandex.cloud/en/docs/compute/concepts/limits)
for compute, RAM and SSD plus public IPv4 availability. The default zone is
`ru-central1-d`. Capacity can prevent launch even with sufficient quota.
There is no fallback to regular pricing.

To change the size or zone, pass the same overrides on every enabled
plan and apply. For example, the original larger configuration uses
`-var='size={cores=288,memory_gib=576,disk_gib=1024}' -var=zone=ru-central1-a`.
Choose a supported CPU and memory combination. Changing zones replaces
the subnet and can replace the VM and its boot disk. Copy out needed
files before resizing or moving a running builder.

## Rent and connect

Run these commands only with separate operational authorization. Set
`SSH_IPV4` to the operator's public IPv4 address without a prefix length.
Review the full interactive plan before confirming.

```sh
bazel run //infra/dev/yc:tf.plan -- -var=enabled=true -var="ssh_ipv4=${SSH_IPV4:?}"
bazel run //infra/dev/yc:tf.apply -- -var=enabled=true -var="ssh_ipv4=${SSH_IPV4:?}"
```

The `address` output is a dynamic public IP. Only TCP 22 from that one address
is allowed inbound. Use the [shared cloud-init](../../cloud_init/README.md)
`ansible` account with an authorized key. Verify the SSH host key through a
trusted channel before connecting. Recheck the address after a stop.

Use the development SSH certificate with a dedicated OpenSSH known hosts
file. Match the Ed25519 fingerprint to the instance's cloud-init output
from the [authenticated serial log](https://yandex.cloud/en/docs/compute/operations/vm-info/get-serial-port-output)
before trusting the key. Keep the file outside version control and use
its absolute path. Recheck the key and address after recreation.

```sh
export YC_BUILDER_KNOWN_HOSTS=/absolute/path/to/verified_known_hosts
bazel run //infra/dev/yc:ssh -- "${BUILDER_IPV4:?}" 'nproc'
```

Install build prerequisites on the rental with the same verified host file.
The playbook uses Fedora packages for host utilities, compilation headers
and the runtime libraries used by QEMU. The [shared Android installer](../../../tools/android/README.md)
downloads missing SDK and NDK packages on the VM. The playbook only targets
the temporary builder.

```sh
export YC_BUILDER_IPV4="${BUILDER_IPV4:?}"
bazel run //infra/dev/yc:ansible
```

On the VM, set the paths for Bazel in the build shell.

```sh
export ANDROID_HOME="$HOME/Android/Sdk"
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/current"
```

## End the rental

[Preemption](https://yandex.cloud/en/docs/compute/concepts/preemptible-vm)
can stop the VM at any time and each run lasts at most 24 hours.
**The SSD remains [billable](https://yandex.cloud/en/docs/compute/pricing)
while stopped.** There is no cleanup job. Copy out needed work before deletion.
Applying this root with `enabled=false` **or omitting the opt-in** removes the
VM, its auto-deleting boot disk and the dedicated network resources.

```sh
bazel run //infra/dev/yc:tf.plan -- -var=enabled=false
bazel run //infra/dev/yc:tf.apply -- -var=enabled=false
```

Review the deletion plan before confirming. Verify the disabled plan is empty
after teardown and check for residual disks if creation or deletion failed.

## Check a failed rental

Use `//infra/dev/yc:yc` for read-only diagnostics. It runs the
[pinned CLI](../../../tools/yc/README.md) with a temporary profile for the dev
folder account. The dedicated selector skips the Terraform backend. The account
has administrative permissions in its folder, so keep changes in Terraform.

Confirm the folder name is `src-infra-dev` before listing resources. Filter
the results to avoid printing instance metadata or public addresses.

```sh
folder=$(bazel run //infra/dev/yc:yc -- config get folder-id)
bazel run //infra/dev/yc:yc -- resource-manager folder get --id "$folder" --format json | jq '{name, status}'
bazel run //infra/dev/yc:yc -- compute instance list --format json | jq 'map({name, zone_id, status})'
bazel run //infra/dev/yc:yc -- compute disk list --format json | jq 'map({name, zone_id, type_id, size, status})'
bazel run //infra/dev/yc:yc -- vpc address list --format json | jq 'length'
```

[Quota Manager](https://yandex.cloud/en/docs/quota-manager/operations/list-quotas)
reports Compute and VPC limits at cloud scope. The folder account may receive
`PermissionDenied`. Report the access limitation and leave usage and limits
unknown. Keep the same identity.
