# Offline verification

The new test failed on the empty chart. After implementation,
`bazel test //projects/helm_charts:all` passed all three tests. The
MetalLB test rendered two releases and rejected missing, empty, blank
and malformed inputs. The documented example produced one pool for
`192.0.2.50/32` with automatic assignment disabled, restricted allocation
to `traefik`, and referenced only that pool in the advertisement.
No live IP allocation or network announcement was tested.
