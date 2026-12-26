## 1. Independent tracking deployment

- [x] 1.1 Separate tracking startup from coordinator setup and validate both paths.

## Archive review

The coordinator defaults to enabled. Its installation, startup, wait and
restart paths are guarded separately from the tracking service.
