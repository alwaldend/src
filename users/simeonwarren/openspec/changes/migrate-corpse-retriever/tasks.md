## 1. Move the Markdown edition

- [x] 1.1 Inventory the original 812 entries and their source keys.
- [x] 1.2 Publish and pin identical bytes under the SRI layout.
- [x] 1.3 Verify all build outputs and remove the 812 old objects.
- [x] 1.4 Compare the final inventory and contents with the source digests.
- [x] 1.5 Move all entries into chapter directories with language-specific S3 paths.
      Verify all 812 outputs and retire the flat keys.

## Chapter titles

- [x] Use the source headings and compare the manifest and EPUB with the previous edition.

## Verification

The post-move inventory contained 812 SRI keys, no old keys and no delete
markers. All 20,090,254 bytes matched the original files in both the Bazel
output and a fresh reader download after removal.

The chapter layout has 812 language-specific objects and no flat keys.
Every Markdown digest matched its original. The manifest and EPUB navigation
matched all 812 source headings, including the two entries titled 第37章.

Replacing the title table with Markdown headings and the individual pins
with a JSON integrity map preserved the manifest and EPUB byte for byte.
