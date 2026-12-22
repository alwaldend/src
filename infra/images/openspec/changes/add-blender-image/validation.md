The smoke command rendered the factory cube to a 96 × 54 PNG with Cycles CPU
and networking disabled. Its pixels matched the render from the versioned
Podman image. The publication test and ORAS both confirmed the pinned
manifest digest. The smoke test required no GPU rental.

Regenerating the Ubuntu lock with an additional unselected package
(`libmd0`) left the Blender runtime dependencies and image digest unchanged.
The committed lock retains the original 16 packages.

The direct path check failed on the previous launcher. The rebuilt image
resolved `blender` to `/opt/blender/blender` and produced the same pixels.
The standalone Bazel toolchain also reported Blender 5.3.1.

On 2026-12-22 both Docker Hub uploads completed through the Images AppRole.
The public tag API returned the pinned Linux AMD64 manifest for each release.
The Docker AppRole plan showed no drift after adding the Images entity.

Changing the Blender image environment for an offline rebuild changed the
generated publication digest and preserved both tags. Restoring the original
environment reproduced the previous inventory. The publication test checked
both digests against the corresponding Bazel image output.
