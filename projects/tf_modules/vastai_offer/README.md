---
title: Vast.ai offer selection
description: Shared marketplace filters and ranking for GPU rentals
---

This read-only module returns the first eligible offer as `id`.
The [Llama rental](../../../infra/llama/tf_setup/README.md) and
[shared application module](../vastai_instance/README.md) use that ID
to create their own instances. Set `direct_port_count` to include SSH
and every directly published service port. Pass the same `disk_gb` to
the search and the rental so the hourly quote includes the requested storage.

Offer selection requests one verified datacenter NVIDIA GPU, an amd64 host with
CUDA 12.9 compatibility, at least 32 GiB VRAM, 99% reported reliability and the
requested disk and port capacity. Vast calls its
certified tier [Secure Cloud (Datacenter)](https://docs.vast.ai/guides/instances/choosing/find-and-rent).
The returned offer must confirm `hosting_type=1` and `verification=verified`.
Missing tier data, insufficient memory, and excessive hourly price are rejected.
There is no fallback to community hosts or smaller GPUs. `min_gpu_ram_gb` can
raise the floor. `offer_id` retains all constraints.

The default USD 1/hour ceiling includes requested disk. It does not cap transfer
charges, continuing storage, or total duration.

The shared offer declaration caps both download and upload transfer rates at
USD 0.04/GB, in addition to hourly-price and host requirements. The evaluator
inherits the same transfer limits.

The [offer declaration](offer_defaults.json) also defines two search orders.
`short` requests the lowest download price per GB first. `long-running`
requests the lowest hourly price including disk first. Both ask Vast.ai to
break ties using the other price and then faster downloads. The marketplace
can return tied offers in a different order. The offer module defaults to
`long-running` to preserve hourly priority for existing consumers. ComfyUI
defaults to `short`. A mode change alone does not replace an existing contract.

The [provider acceptance tests](../../vastai_terraform_provider/README.md)
exercise the selection policy through the application module against a local API fixture.
