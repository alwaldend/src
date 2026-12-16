## 1. Product graph

- [x] 1.1 Declare the locked checkout and host inputs and select the generic x86-64 product.
- [x] 1.2 Publish the combined graph and test its included files.

The pinned Ninja queried systemimage in a fixture graph. A reduced
checkout reached real product configuration and stopped at the missing
Virtualization product makefile. Full checkout validation remains pending.
