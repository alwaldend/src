## 1. Audit and repair

- [x] 1.1 Enumerate all docs targets and restore missing declarations; verify analysis succeeds.
- [x] 1.2 Exclude generated release documentation from site inputs and inspect the dependency graph.
- [x] 1.3 Inspect the completed website archive for release records and project binaries; retain a repeatable inventory receipt.
- [x] 1.4 Validate affected targets and deliver the changes with the site rollout.

## Archive review

All 556 docs targets and clean archive passed. b059c996c and 3453adb35 cover
release and staging. Static hosting tasks 18.3–18.4 confirm publication and
trusted HTTPS.

## Packaging check during archival

Adding multiple capabilities exposed five documentation groups that flattened
all specs to the same filename. The DNS, Download, F-Droid, Repos and Vault
tool packages now preserve the path of each capability. To check for this
collision, build the owners' OpenSpec documentation targets alongside the
workspace validation suites.
