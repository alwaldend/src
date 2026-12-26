## Why

Agents repeatedly load unrelated delivery steps and invoke Bazel for adjacent
read-only operations. This increases both context size and approval work.

## What Changes

Route delivery readers by forge and task phase, use bounded OpenSpec summaries
and explain safe launcher and command reuse. Keep the existing authority,
validation, publication and recovery contracts.

## Capabilities

### Modified Capabilities

Guidance and examples only. The OpenSpec launcher owns its new summary behavior.

## Impact

AL lifecycle skills and their decision cases.
