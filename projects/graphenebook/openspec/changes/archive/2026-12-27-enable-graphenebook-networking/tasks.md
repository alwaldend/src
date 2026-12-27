## 1. Connect the development session

- [x] 1.1 Test network selection, output isolation and failure handling.
- [x] 1.2 Provide private outbound networking by default with an offline option.
- [x] 1.3 Verify the guest, viewer, host ports and teardown and update usage.

## Verification

The launcher tests cover flag parsing, DNS selection and waiting for
Android to select a default network. In a local KVM run with the saved
Soong outputs, Vanadium loaded `https://example.com` and Firefox displayed
the upstream Cuttlefish controls. A concurrent offline session had only
loopback on the viewer side and no default network in Android. The host
gained no Cuttlefish interfaces or listening ports for ADB and WebRTC.

A separate process test reproduced a surviving namespace child after
the launcher was killed. With the parent-death signal set, the same
test left no namespace child.
