## 1. Document the development run

- [x] 1.1 Show the build inputs, disposable session, client choices and network paths.
- [x] 1.2 Publish the diagrams with the README and check both rendered themes.

## Verification

Built the `:dev_run`, `:dev_network` and `:docs` targets and inspected
both themes. Checked the sequence against the launcher and the network
paths against the bridge setup and Cuttlefish host services.

A disposable online session using the saved desktop images reached Home
with both setup flags set. Vanadium loaded example.com. Exiting the
client removed the session directory.
