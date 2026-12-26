## 1. Product graph

- [x] 1.1 Declare the locked checkout and host inputs and select the generic x86-64 product.
- [x] 1.2 Publish the combined graph and test its included files.

The pinned Ninja queried systemimage in a fixture graph. A reduced
checkout reached real product configuration and stopped at the missing
Virtualization product makefile.

## 2. Complete checkout

- [x] 2.1 Load the product graph and query its system image with the pinned Ninja.

The full checkout generated the combined graph. The pinned Ninja loaded
its exported files and resolved systemimage to the generic x86-64 system
image without executing image actions.

## Archive review

The manual graph and graph_test targets export the generic x86-64 graph. The
full-checkout record confirms the pinned Ninja resolved systemimage without
building it.
