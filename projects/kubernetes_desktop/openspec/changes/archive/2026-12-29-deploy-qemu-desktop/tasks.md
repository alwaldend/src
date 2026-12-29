## 1. Launch the cluster

- [x] 1.1 Test matching private credentials, loopback forwards and isolated operation.
- [x] 1.2 Bootstrap one disposable guest, retrieve its kubeconfig and clean up on shutdown.

## 2. Deploy and iterate

- [x] 2.1 Stage the development Kustomization and wait for node readiness before applying it.
- [x] 2.2 Allow redeployment against the running session and refuse missing sessions.
- [x] 2.3 Document both modes, test failure handling and verify a real guest deployment.

## Verification

A real headless TCG boot reached a Ready node and applied the
`kubernetes-desktop` namespace. The deploy target reapplied it without
rebooting. Both management ports listened only on loopback. Before launch
and after shutdown the target refused to deploy. On normal exit and a
forced startup timeout the launcher removed the session. The cached disk
checksum was unchanged.

The isolated boot test reached a healthy Talos API. Focused tests checked
matching credentials, adjustable ports, one bootstrap request, private
files, readiness polling and the rendered development manifests. Regression
tests reproduced credential reuse across launches and a missing staged
`.yml` resource. They passed after assigning a unique path to each guest,
checking the kubeconfig between calls and staging both YAML extensions.

An intermittent bootstrap failure exposed an early API response while
etcd still waited for the container runtime. The readiness test covers
the transition from Waiting to Preparing before a single bootstrap call.
An alternate firmware path and a namespace with labels also exercised
the connected test arguments and the rendered YAML check.
