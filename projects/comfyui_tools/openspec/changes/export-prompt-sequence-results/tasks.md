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
