## 1. Host commands

- [x] 1.1 Declare the source inputs and build the four release commands.
- [x] 1.2 Exercise the executables in worker and clean builds and document use.

The smoke test ran with a local repository override containing the eight
locked projects used by Microfactory. Both execution modes produced the
same four binaries as the upstream driver stopped before launching Soong.
Wildcard tests passed without the override or a full source sync.

## 2. Blueprint

- [x] 2.1 Build the primary builder with the release's Blueprint and Ninja.
- [x] 2.2 Verify the builder interface, plugin loading and clean execution.

With a local repository override, the smoke test rejected a core-only
binary and passed after adding the pinned AIDL, HIDL and XSDC projects.
The worker and clean sandbox produced identical binaries. This covered
13 locked projects, including selected Ninja and Toybox prebuilts from
build-tools. A full checkout and its complete plugin set remain unverified.

## Archive review

Manual targets build the four host tools and soong_build. The later
add-soong-build task 9.1 confirms full-checkout Microfactory and Blueprint
plugin checks.
