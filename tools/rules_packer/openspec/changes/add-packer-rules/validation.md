# Validation

Run `bazel test //tools/rules_packer/...` from the repository root. The Packer
fixture checks formatting and validates a template requiring the pinned
XenServer 0.12.0 and Yandex Cloud 1.1.3 plugins. Removing either plugin from
a copy of the generated invocation caused validation to report that plugin as
missing. A Linux ARM64 configured query selected both ARM64 archive binaries.

```sh
bazel run //tools/rules_packer/test:fixture.build -- -var=manifest_path=verification.json
```

On Linux x86-64, Packer created `verification.json` in the reported working
directory. Its only build record had name `fixture` and builder type `null`.
The build name in Packer output was `offline.null.fixture`, using the string
from the declared data file.
