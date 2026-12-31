## Offline acceptance

The new mock test initially failed with undeclared resources. All four plans in
`//infra/dev/yc:tf_tests.test_test` now pass. They cover absence by default,
missing and unrestricted SSH sources, and the enabled shape in a nondefault
zone with its SSH group attached. The disk is inline with auto-delete enabled.

Formatting and backend-free validation passed with the pinned Yandex 0.203.0
provider. The built plan and apply targets package only the builder configuration,
shared cloud-init and that provider. The generated AL configuration selects the
dev AppRole, dedicated backend and matching IAM key injector for `tf=yc`.

The [operator guide](../../../../yc/README.md) links the documented platform,
preemption, quota and storage constraints.

## Partial deployment on 2026-12-31

The authorized apply created the network, subnet and security group. Yandex
rejected VM creation in `ru-central1-a` with `ResourceExhausted`, citing memory
quota and two additional unspecified violations. The
[folder check](../2026-12-31-add-builder-diagnostics/evidence.md) found no VM,
disk or public address. Guest boot and access remain unverified.
