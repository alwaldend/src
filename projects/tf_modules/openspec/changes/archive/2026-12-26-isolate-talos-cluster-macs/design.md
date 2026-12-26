## Decisions

Hash the cluster name and hostname as a JSON pair so distinct values
have unambiguous boundaries. Keep the existing locally administered
prefix and use the same generated address for the VM and its network seed.

## Risks

Renaming the cluster or a node changes its MAC address. Keep both stable.
