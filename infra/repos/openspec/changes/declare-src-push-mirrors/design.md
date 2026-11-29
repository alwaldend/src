## Design

Declare each destination under `forgejo.push_mirrors` in its repository
catalog file. The catalog projects the destination entries to one flat
map for Terraform with stable repository-and-forge keys.
An external destination uses its own key and a Vault record containing
its clone URL, leaving repository management with the destination owner.
