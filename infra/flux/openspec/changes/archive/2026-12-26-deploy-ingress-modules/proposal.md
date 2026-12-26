## Why

The single-node Flux installation and its two ingress routes need live
verification before temporary state moves can be retired.

## What Changes

Deploy the Flux setup and workload roots, verify the Operator on both
routes and retire the four Helm moves and one DC1 DNS move.

## Impact

Keep the private and public trust policies, existing release names and
the Operator URL. The retired worker no longer needs a DNS record.
