## Decisions

Use the digest of the upstream multi-platform index. Fetch the index by both tag and digest and compare the bytes. Keep the existing single-image publication target and leave the Helm chart and CLI on independent pins.

## Verification

Compare the inventory with the Deployment, build the publisher offline and check that the mirrored index preserves the upstream platforms.
