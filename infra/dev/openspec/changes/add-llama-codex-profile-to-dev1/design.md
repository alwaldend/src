## Approach

An explicit dev Ansible target installs the profile as the managed workstation
user. It composes the dev SSH identity with named llama Vault authentication
and uses the workstation's managed repository path for the launcher.
