## 1. Define runner acceptance and tool inputs

- [ ] 1.1 Write smoke, failure, cancellation, and concurrent-run acceptance
      scenarios before runner implementation. Verify each runner requirement has
      an observable result and retained artifact.
- [ ] 1.2 Resolve compatible Molecule, QEMU, and seed-image tools through
      repository dependency workflows and reuse the Fedora image pin. Verify
      tool versions, image format and checksum, and a disposable guest's boot,
      SSH, package access, and selected accelerator; retain the smoke artifact.

## 2. Implement shared Molecule and QEMU integration

- [ ] 2.1 Add the shared Bazel test integration using declared package mappings,
      tools, scenarios, and guest inputs. Verify the staged collection preserves
      executable binaries and loads the exact candidate with isolated Ansible
      configuration and no inherited infrastructure credentials.
- [ ] 2.2 Implement shared create/destroy playbooks and owned QEMU lifecycle
      commands with fresh overlays, seed material, virtual disks, and loopback
      ports. Verify successful teardown, repeatable destroy, bounded boot
      failures, and distinct resources for two concurrent smoke runs.
- [ ] 2.3 Test Molecule's native teardown and add only the supervision needed
      for handled-signal cleanup. Inject a verification failure and a
      cancellation; verify non-success status, retained diagnostics, no surviving
      owned process, no leaked test credentials, and documented abrupt-exit
      recovery.
- [ ] 2.4 Declare opt-in execution, cache, platform, timeout, and any proven
      runtime network/sandbox requirements. Verify two explicit invocations
      execute twice, missing prerequisites fail clearly, and ordinary build
      actions remain sandboxed and offline.

## 3. Integrate and deliver the tooling contract

- [x] Document the offline ISO build and live signed SSH flow with a diagram.
- [x] Restore the Dagre layout and verify the two Molecule-to-QEMU labels and
      the simplified Vault label in the rendered diagram.
- [x] Place the Bazel group above the live test in the rendered diagram while
      retaining Dagre and the left-to-right flow.
- [ ] 3.1 Add the owning README, Bazel packages, and OpenSpec validation
      registration. Verify the tool and its specs are discoverable, and that
      the public test interface and runtime exceptions are documented.
- [ ] 3.2 Run complete runner acceptance and the linked collection consumers
      against the same candidate. Verify retained outputs, clean teardown,
      package mapping fidelity, and no credential leakage.
- [ ] 3.3 Run OpenSpec, affected semantic lint, and repository quality checks;
      commit and publish through al-delivery. Archive only after runner
      acceptance passes and verify consumer links point to the stable spec or
      archived change.

## Pending acceptance

Nine tasks remain open. Run and retain complete guest acceptance including
concurrent isolation, failure and cancellation teardown, then verify linked
collection consumers.
