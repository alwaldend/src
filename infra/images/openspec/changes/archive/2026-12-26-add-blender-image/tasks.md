## 1. Headless rendering

- [x] 1.1 Package the Linux toolchain and pinned runtime libraries on the shared Ubuntu base.
- [x] 1.2 Render a frame offline from the built layout and document the SSH workflow.
- [x] 1.3 Use the release inventory for the local tag and verify the publication digest.
- [x] 1.4 Share the Ubuntu APT lock and select only the runtime packages each image needs.
- [x] 1.5 Install Blender under /opt/blender and verify direct executable lookup without a launcher.
- [x] 1.6 Publish the Ubuntu base and Blender worker to Docker Hub.
- [x] 1.7 Select all versioned tags for one registry from a shared layout pin.
- [x] 1.8 Generate publication digests from the selected layouts and keep only tags in the release configuration.

## Archive review

Blender selects runtime packages. Validation records an offline PNG render,
unchanged image for an unrelated package and matching registry digests.
