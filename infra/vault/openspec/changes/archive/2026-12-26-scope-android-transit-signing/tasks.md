## Implementation

- [x] Configure both signing policies and verify application key isolation.

## Archive review

Each Android application enables Transit signing under a distinct module name.
The shared policy derives signing paths from that name.
