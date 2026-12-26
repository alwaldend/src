---
title: Local inference provisioning
description: Retained Yandex Cloud resources for Local Inference
---

This stage retains the Yandex Cloud network, security group, encrypted boot
disk, KMS key, and delegated DNS zone. The retired GPU VM is absent. Terraform
forgets any remaining instance binding without deleting the VM through the
provider. The provisioning stage no longer exports a host address.

The component AppRole is owned by `infra/vault/tf`. The stage requires
`image_id` for the retained boot disk and `admin_ipv4_cidrs` for the retained
security group. The wrapper injects the Yandex credentials and state backend.
The existing deployment inputs are Fedora 43 image `fd8iku26nnkveh8s4di1` and
`admin_ipv4_cidrs = ["0.0.0.0/0"]`.

Run offline formatting with
`bazel test //infra/local_inference/tf_setup:tf_tests.fmt_test`.
The `:tf_setup.plan` target contacts Vault and Yandex Cloud. The public
delegation and CNAME remain in the independent
[DNS Terraform root](../dns/README.md).

## Provisioning history

On 2026-11-03, the approved folder/account prerequisite completed with nine
additions. The provisioning apply created the six supporting resources,
including the encrypted disk, but Yandex rejected VM creation because the
memory quota was exceeded in `ru-central1-a`, with one further unspecified
quota violation. No VM was created or booted.

The operator then requested another availability zone and authorized replacement
of unused component resources. The `ru-central1-b` attempt replaced the subnet
and deleted the old unused disk, but Yandex rejected the new disk with
`ResourceExhausted: Resource allocation is restricted`. That left five resources:
the subnet, network, security group, KMS key and child DNS zone. The boot disk
and VM were absent; disk destruction protection was restored.

The indexed incident listing described zone b as unavailable. A later live
zone-status read reports b `UP`, while the cloud's b CPU, RAM and SSD allocation
quotas remain zero. The [platform support table](https://yandex.cloud/en/docs/compute/concepts/vm-platforms)
does not support either V100 platform in zones d/e.

The operator then selected a return to `ru-central1-a` with a smaller VM.
`gpu-standard-v2` retains one 32 GB V100 and eight vCPUs while reducing host RAM
from 96 GiB to 48 GiB. Provisioning remains subject to cloud quotas and capacity.

The smaller attempt created the disk and replaced the subnet in `ru-central1-a`,
but VM creation still exceeded the memory quota, with one additional unspecified
quota violation. No VM was created or booted. A subsequent read with the cloud
management identity verified the correct target cloud and showed sufficient
published RAM, CPU, GPU and dynamic-IP headroom for the 48 GiB configuration.
Those later values do not establish the second earlier violation or prove that
a quota increase was necessary. The component identity cannot read cloud-level
quotas; the cloud-management identity can.

After the operator reported increased quota, a fresh 48 GiB retry passed the
initial quota check but failed during allocation with `Not enough resources`.
Operation `fhmvss42r60r4mrqmcp7` completed with error code 8 and no further
details; no VM was created or booted. The operator then authorized restoring
the original 96 GiB Broadwell configuration after increasing RAM quota.

That original-size retry also failed allocation with `Not enough resources`,
in operation `fhmk1pqi4vth1k6f4oj6`. Both V100 configurations have therefore
failed their tested regular-capacity requests in zone a. Six supporting
resources remain, including the encrypted disk; no VM exists. Further attempts
need a changed allocation condition or a selected alternative.

A preemptible V100 retains the requested GPU and VM size but may be stopped
by Yandex at any time, with a maximum 24-hour run. The larger Gen2 option in
zone d provides 80 GB VRAM and requires at least 144 GiB host RAM, additional
quota and a compatible UEFI image. Those alternatives require an operator
choice before changing the current regular V100 configuration.

The operator selected the preemptible V100 alternative after both regular
configurations failed allocation. This keeps the original GPU, eight vCPUs,
96 GiB RAM and encrypted disk while setting `preemptible = true`. Yandex may
stop it at any time and each run lasts at most 24 hours. The initial creation
must still be followed immediately by a verified stop. Preemptible mode does
not establish available capacity or GPU-driver readiness.

The 96 GiB preemptible attempt also failed allocation, in operation
`fhmp4c79geskjtismueq`. The next retry uses the earlier approved 48 GiB
Cascade Lake shape with the same preemptible policy, GPU capacity and disk.

The 48 GiB preemptible attempt also failed with `Not enough resources`, in
operation `fhmljpjc6622s8uo7jlk`. No VM exists. The configuration remains
preemptible Cascade Lake V100 in zone a, ready for a fresh authorized retry
after allocation conditions change. Kazakhstan's region-specific platform
limits list only the 24 GB T4i GPU, below the requested 32 GB VRAM; no
Kazakhstan VM was attempted.

The subsequent larger-GPU trials tested A100 80 GB in zone a and Gen2 80 GB
in zone d. After the operator increased zone-a CPU quota, A100 requests
reached allocation but failed with `Not enough resources` in both regular
and preemptible modes, including with legacy PCI topology V1. The Gen2
attempt was rejected by zone-d memory quota plus another unspecified quota;
its published GPU quota was also zero. These errors do not identify which
physical resource was unavailable.

The last candidate requested a preemptible A100 in zone a. No VM was created
or booted during those attempts. The supporting resources remain managed. The
[change evidence](../openspec/changes/archive/2026-12-26-extract-local-inference-provisioning/evidence.md)
records the exact configurations and operation IDs.
