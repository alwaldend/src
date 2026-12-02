---
title: ComfyUI workflow nodes
---

This package owns the `Prompt Sequence` and `Save Prompt Sequence` nodes.
In `line` mode, each nonempty line is one panel. Blank and whitespace-only
lines are ignored. The image-generation installer stages the runtime module.
One optional multiline negative prompt is shared across every panel without
splitting or adding the positive context. It is appended to the existing inputs;
the third output is scalar text, while prompt and filename outputs retain their
original list slots. Existing four-input workflows remain accepted with an empty
negative output.

One Run stays one native ComfyUI job, so its outputs stay grouped in media.
Every run gets a fresh UUID prefix, for example
`comic_5ba8d9cae1374e90aeed4482cf57841c_001`; the remaining panels use the same
UUID and increasing suffixes. Unchanged text queued again creates a new run
identity rather than reusing cached output filenames.

Current sequence workflows pass their model through the node's optional MODEL
input/output. A wrapper on a cloned native model patcher displays `Panel 2 of 3`
as native sampler progress text while the sampler's step counter continues to
work. Sampling and conditioning are unchanged. Older graphs retain their first
three output slots and still work; import the current workflow to add the model
connection required for panel progress.

`Save Prompt Sequence` collects the decoded image batches and the sequence's
text and filenames in one call. It publishes the first generated PNG as a
standalone thumbnail, a vertical scroll PNG, and a ZIP. The scroll image
places the panel number, filename and sequence entry above each image. The
sequence entry comes from the `sequence_prompt` output and excludes shared
context and negative text. The original images retain their sequence and
batch order inside the archive.

See the [workflow instructions](../../README.md#prompt-sequences)
for panel input and the boundary between shared references and panel continuity.
