## 1. Build

- [x] 1.1 Pin the approved OCI inputs and declare the local NoCloud consumer.
- [x] 1.2 Implement offline disk assembly and document execution requirements.

## 2. Verify

- [x] 2.1 Build the disk, inspect its partitions and confirm guest agent inclusion.
- [x] 2.2 Verify the standalone rule and repository checks.

## 3. Imager toolchain

- [x] 3.1 Register the shared imager, remove the per-disk imager attribute and document configuration.
- [x] 3.2 Verify toolchain selection, missing registration and disk outputs in both workspaces.

## 4. Ruleset defaults

- [x] 4.1 Move the imager pin, pull and registration to the ruleset and retain the independent CLI and guest extension.
- [x] 4.2 Verify the default in both workspaces and exercise a consumer override.

## 5. Configurable builder

- [x] 5.1 Move default OCI data to the toolchain lock and generate registrations from the lock or root module tags.
- [x] 5.2 Verify default and overridden builds, invalid selections and execution platform constraints.

## 6. Local upgrade installer

- [x] 6.1 Assemble an installer offline from the verified base, guest extensions and imager.

## 7. Upgrade consumers

- [x] 7.1 Provide a reusable upgrade target with configurable node roles, installer, registry trust and extension checks.
- [x] 7.2 Test a second cluster layout and registry, including optional trust and extension checks.

## 8. Derive upgrade inputs

- [x] 8.1 Bind the implicit clients, cluster roles, installer metadata and registry trust without per-upgrade settings.

## 9. Native discovery

- [x] 9.1 Validate discovered IDs, roles and addresses before upgrade and between reboots. Exercise malformed and changing membership.

## 10. Client configuration

- [x] 10.1 Assemble the client configuration in memory from the selected cluster and injected credentials.

## 11. Installer identity

- [x] 11.1 Resolve the release tag for verification and submit the canonical digest reference used by containerd.

## Current behavior at archive

Commit 4df3052e9 removed the standalone module. Root module registration,
offline assembly, upgrades and membership checks remain in place.
