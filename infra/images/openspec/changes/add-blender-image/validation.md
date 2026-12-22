The smoke command rendered the factory cube to a 96 × 54 PNG with Cycles CPU
and networking disabled. Its pixels matched the render from the versioned
Podman image. The publication test and ORAS both confirmed the pinned
manifest digest. No registry push or GPU rental was performed.

Regenerating the Ubuntu lock with an additional unselected package
(`libmd0`) left the Blender runtime dependencies and image digest unchanged.
The committed lock retains the original 16 packages.

The direct path check failed on the previous launcher. The rebuilt image
resolved `blender` to `/opt/blender/blender` and produced the same pixels.
The standalone Bazel toolchain also reported Blender 5.3.1.
