## 1. Snapshot extraction

- [x] 1.1 Restore the preserved typed raster E2E first and adapt its sequence fixtures to supported state diagrams; verify its declared inputs and existing failure cases.
- [x] 1.2 Extract the typed exporter/rule and adapt viewer preparation to current geometry/depth/drawing-buffer APIs; verify exact dimensions, framing, font loading, and PNG/WebP output through snapshot E2E artifacts.

## 2. Documentation consumers

- [x] 2.1 Generate light/dark sample and architecture images and consume them through the shared website image partial; verify source-to-image packaging and theme selection with site E2E.
- [x] 2.2 Update README, gallery, and landing examples for static and interactive views; inspect representative rendered images and built pages.

## 3. Delivery

- [x] 3.1 Run browser/snapshot/consumer acceptance, repository quality, affected semantic lint, and strict OpenSpec; retain repeatable image and verification artifacts.
- [x] 3.2 Review the complete snapshot-only source and record its standalone delivery scope against current master. Exact candidate, publication, and remote review state belong to the ignored AL delivery receipts.

## Archive review

The typed snapshot exporter and tests cover output, size and theme options.
Static consumers use both dark and light snapshots.
