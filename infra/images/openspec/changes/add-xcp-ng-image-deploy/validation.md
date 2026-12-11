# Validation

Both ISO templates passed `packer validate` against the pinned Vates 0.12.0
plugin using an example ISO URL, mock endpoint details, and a disposable
Fedora SSH key. `bazel test //infra/images/...` built both deploy launchers and
ran the format and OpenSpec checks. The Talos completion script returned
success for an `installed` response and failure for a `failed` response in a
local CLI fixture. The boot command uses the published Fedora 44 installer paths and the volume
label verified from the netinst ISO. These checks did not boot an installer
or contact XCP-ng.
