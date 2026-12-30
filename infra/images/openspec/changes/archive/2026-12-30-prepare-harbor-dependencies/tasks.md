## 1. Stage the Harbor inventory

- [x] 1.1 Move the OCI inventory and publisher to the dependencies change.
- [x] 1.2 Build the publisher offline and compare the selected images with the pinned chart.

## Verification

The offline test rendered the pinned chart with Trivy disabled. All seven component tags match the inventory, including initialization containers. The publisher build included the unchanged image pins. No files were published.
