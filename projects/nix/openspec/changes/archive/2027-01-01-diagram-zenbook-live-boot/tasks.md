## 1. Document the live boot path

- [x] 1.1 Trace the firmware, loader, kernel, initrd and live store against the Nix configuration.
- [x] 1.2 Publish one Mermaid diagram in the Nix README and inspect the light and dark renders.

## Evidence

Checked the diagram against the Zenbook module, ISO assembly, locked
NixOS mounts and the earlier virtual boot log. The boot partition and
the volume holding the compressed store share one USB drive.

The first build exposed a transitive visibility error for the renderer.
Adding the Nix documentation package to the existing tools consumer
group allowed the project docs and both SVG and WebP pairs to build.
The light and dark renders keep labels clear at phone and article widths.
