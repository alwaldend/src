## Context

A persisted document grant identifies the selected file. No model mirrors input.

## Goals / Non-Goals

Run inference on device without bundling weights or sending drafts over the network.

## Decisions

Use a fresh conversation per check and serialize native work off the UI thread.
Use a concise, app-specific offline prompt. Save only the user's override.
Keep the source untouched on failure and invalidate results after edits.

## Risks / Trade-offs

Check document access with a real large model. Test invalid files, cancellation,
stale results and reset behavior. The CPU runtime must fit in device memory.

## Model storage

On Android 15 the document descriptor exposed the LiteRT-LM header but
reopening its path failed. Cache one complete model via a temporary file
and rename, keyed by source URI and file metadata. Keep the CPU engine
available for a minute after use. Drop the cache on model changes.
