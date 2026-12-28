## Why

Two existing ComfyUI node archives use a worker-specific downloader.

## What Changes

- Declare their current revisions and integrity values with http_archive in third_party and regenerate the root module includes.

## Capabilities

No behavioral changes.

## Impact

This moves existing pins and introduces no new upstream software.
