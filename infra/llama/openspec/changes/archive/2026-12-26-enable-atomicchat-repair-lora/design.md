## Context

The Vast image starts llama.cpp before the Ansible context and vision tasks run.

## Decisions

Keep the revision and checksum in the llama playbook. Match the active model repository and add the adapter within the existing restart and recovery block. Verify the default scale through the local adapter endpoint.

## Risks

A model update may require a new adapter. Verify the shard identities against the publisher's v6 release before deployment.
