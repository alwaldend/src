## Why

Image generation needs the same Ubuntu base and locked packages as other GPU workers.

## What Changes

Allow the worker to use the base and publish a selectable subset of the existing interpreter and runtime libraries. Update the publication example.

## Impact

Only the image-generation consumer selects these packages. Other images retain their inputs.
