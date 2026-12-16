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
