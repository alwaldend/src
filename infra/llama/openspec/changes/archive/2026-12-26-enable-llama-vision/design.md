## Decisions

Keep the checked-in Terraform bootstrap compatible with the existing rental. The Ansible deployment selects the checksum-pinned F16 projector when the serving model is from the matching repository. It configures vision and context in one restart, checks the reported modalities, and restores the previous startup arguments on failure.
