## 1. Dependency and acceptance

- [x] 1.1 Add the explicitly approved pinned FontTools dependency through the owning lock and manifest generators.
- [x] 1.2 Add an end-to-end generated-font coverage and metrics check before changing the renderer.

## 2. Render and deliver

- [x] 2.1 Subset native fonts through a declared hermetic tool and pass generated-font and browser checks.
- [x] 2.2 Measure the real website archive and publish the verified renderer and documentation changes.

## Archive review

The pinned fontTools subsetter and native_font_test check reduced size,
retained glyphs and geometry.
