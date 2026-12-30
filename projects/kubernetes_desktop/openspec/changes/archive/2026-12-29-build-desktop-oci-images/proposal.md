## Why

Building the GNOME and Firefox images depends on host Podman storage and
networked package installs. The image targets currently emit Talos cache
entries, which makes the images hard to inspect or reuse directly.

## What Changes

- Build native OCI layouts for GNOME and Firefox from locked package inputs.
- Share the runtime and keep application files in independent layers.
- Convert the layouts to the Talos image cache separately.

## Capabilities

### New Capabilities

- `desktop-images` defines the image outputs and the cache conversion.

### Modified Capabilities

None.

## Impact

The project image packages, Ubuntu package pins, local image cache and
build instructions change. The guest still runs GNOME and Firefox on
the same display and keeps its profile until the VM shuts down.
