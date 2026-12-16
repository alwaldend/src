## Why

The smallest linked DeepSeek build exceeds the rental's 100 GB disk.

## What Changes

Add an opt-in DeepSeek profile and allocate 350 GB for its repository with a USD 1.05 hourly limit.

## Capabilities

### New Capabilities

- `model-storage` selects rental disk capacity by model repository.

### Modified Capabilities

None.

## Impact

DeepSeek uses CPU expert offload to avoid placing all weights on the GPU.

Ansible tunes the running DeepSeek service in place using measured CPU and GPU capacity.

Keep one 262144-token slot and a 28 GiB GPU expert cache on the running
DeepSeek rental. Disable the separate host prompt cache to avoid copying
a long slot into RAM during compaction.
