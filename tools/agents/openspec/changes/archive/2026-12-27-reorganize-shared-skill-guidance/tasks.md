## 1. Guard against regressions

- [x] 1.1 Exercise the documented Vault command with dummy input and a stub consumer, including export and failure cases.
- [x] 1.2 Verify the routing test detects exchanged task assignments and the authoring guide covers routing.

## 2. Organize shared procedures

- [x] 2.1 Focus layout and Bazel skills on their decisions and check the onboarding and validation cases.
- [x] 2.2 Route infrastructure stages to the current owners and compare packaging, DNS and live effects against actual components.
- [x] 2.3 Validate affected skills, offline evaluations, links and discovery together.

## Verification

- The credential test reproduced export to a stub consumer with the old example. The revised command preserved spaces and backslashes, omitted a trailing newline and kept dummy input out of the environment and trace. Empty input, EOF and consumer failure behaved as expected.
- Exchanging the infrastructure and credential routes in the test input failed both assignments. The unmodified table passed with all discovery entries present.
- Checked the stage guidance against component packages, the Vault backend implementation and DNS injection settings. Bazel resolved both Terraform tests and the Ansible syntax test in the Grafana examples.
- Built the affected skills, validated the offline evaluation configurations, checked local links and ran the repository quality suite and semantic lint. A fresh agent passed the component placement and offline check fixture without changing files. The replay did not independently verify skill reads or tool permissions. No live operations were tested.
