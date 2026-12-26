## 1. Sequence outputs

- [x] 1.1 Export the preview and archive through the shared still-sequence builder.
- [x] 1.2 Provide separate text-to-image, shared-source, multi-reference and chained sequence Apps.
- [x] 1.3 Validate generated graphs, App output descriptors and representative exported files.

The pinned CPU runtime returned the preview and ZIP as native job outputs.
Synthetic jobs verified ordering, repeat-run filenames, uploaded reference
bytes, exact API settings and optional App metadata. A separate deterministic
sampler fixture verified that the chained node used full denoise for the
first panel and fed the decoded result into the next panel. The fixtures
used no model weights.

## 2. Output presentation and repeat runs

- [x] 2.1 Export the first image as a thumbnail and caption the scroll image above each panel with its individual sequence prompt.
- [x] 2.2 Export the chained panels within the sampler node and verify successive runs.
- [x] 2.3 Accept fractional denoise values through the chained App control.

The pinned frontend queued the generated Anima and MOSS-Image-heal graph
variants twice each with a deterministic CPU sampler fixture and denoise set
to 0.95 through the widget callback. The terminal node published a fresh
thumbnail, scroll PNG and ZIP on every run. The thumbnail matched the first
archived PNG byte for byte. The scroll PNG placed the sequence entries
above the corresponding panels, and the archive retained the expanded prompts.
The fixture replaced model loading and sampling and used the native queue,
workflow serialization, chaining, decoding and export paths.

## Archive review

Shared graphs route stills to ImagegenSavePromptSequence for thumbnail, scroll
and ZIP exports across fixed, chained and multi-reference graphs (db6a2bc11).
