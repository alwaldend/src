## Decisions

Use the official llama.cpp b13019 UI archive from the upstream revision used by
the deployed inference build. Bazel verifies the archive before Ansible
transfers it to the rental. Follow Image Gen's verified SSH connection
procedure. Set the static UI path through the native llama environment and
reload it with a Supervisor restart of the llama service.
