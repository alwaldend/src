## Why

Image generation needs the same offline account access as the Llama worker.

## What Changes

Share the existing key validation, SSH startup and Ubuntu library selection between both workers.

## Impact

Llama keeps the account key, host fingerprint, port and forwarding restrictions.
