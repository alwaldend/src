## 1. Document the Firefox lifecycle

- [x] 1.1 Trace catalog, launch, display and storage against the implementation.
- [x] 1.2 Update the diagram and text alternative, then verify both themes on the documentation page.

## Verification

The catalog writes the launcher after polling the Kubernetes API. The
launch helper reads the current template and submits a Job. The browser
uses a local Wayland socket and a profile on the guest disk. The QEMU
configuration supplies the virtual GPU.

The site linked both generated SVGs and the published copies matched the
Bazel outputs byte for byte. Checked both themes at full size and at
728 and 390 pixels. The linked SVG supports zoom for small labels.
