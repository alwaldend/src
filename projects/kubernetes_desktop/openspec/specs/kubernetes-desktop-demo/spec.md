# Kubernetes Desktop demonstration

## Purpose

Show how the Firefox launcher and its browser pod change during a GNOME session.

## Requirements

### Requirement: Rebuild the desktop demonstration

Kubernetes Desktop SHALL render a short HyperFrames demonstration showing
only the three recorded windows, with the site's dark background and the supplied
soundtrack excerpt. The layout SHALL stay fixed throughout the edit.

#### Scenario: Render the recorded session without a VM

- **WHEN** a contributor builds the desktop demonstration from the pinned recordings
- **THEN** QEMU fills the left side with the VM launcher above the cluster terminal on the right
- **AND** the three windows stay synchronized and unobstructed from startup through Firefox exit
- **AND** viewers can follow the empty catalog, Firefox installation, launch, visit to example.com and the remaining resources after exit.
