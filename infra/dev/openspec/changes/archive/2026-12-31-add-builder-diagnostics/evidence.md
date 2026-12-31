## Folder check on 2026-12-31

The new runner verified the configured folder ID against the active
`src-infra-dev` folder at 15:48:50 UTC. Between 15:49:39 and 15:49:51 UTC
it listed zero instances, disks and VPC addresses. One builder network and
one builder subnet in `ru-central1-a` remained. One of the two active security
groups matched the builder.

The dev account received `PermissionDenied` for both Compute and VPC cloud
quota lists. No other identity was used. The two additional quota violations
remain unidentified. These checks made no changes to cloud resources.

## Local verification

The initial target query failed because the package lacked a YC runner. The
built AL configuration now selects only the folder injector for `yc=main` and
preserves the `tf=yc` labels on the backend and injector. The existing
`//tools/yc:service_account_test` fixture, builder tests, provider validation,
format and Buildifier checks passed. The Terraform sources are unchanged.
