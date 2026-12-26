## 1. Configure the desktop target

- [x] 1.1 Add a regression test for the desktop graph and vendor files.
- [x] 1.2 Add the desktop graph and image targets using the pinned product.

## 2. Verify the targets

- [x] 2.1 Generate the real desktop graph and check image producers and dependencies.
- [x] 2.2 Verify the declared Bazel outputs and document how to build and validate them.

## Verification

The desktop graph test first failed on the missing graph target. The
complete pinned checkout then generated a combined Ninja graph. Its test
resolved the six image goals, all ten outputs, vendor partition, two
fstab copies, three policy files and the Auditor, App Store and Setup
Wizard packages. The existing GSI graph passed the same query helper.
A small Ninja fixture confirmed that a file referenced only as an input
must fail the check, even though a plain Ninja query accepts it.

Bazel action inspection confirmed the userdebug product, eight-job
setting and exact match with `device/google/cuttlefish/required_images`.
Ninja's dry run planned 182,000 steps. The commands reachable from the
six goals contained no deferred missing-dependency errors.

The desktop configuration still sets `ro.vendor.init_dev_config.path`
to a program absent from the install plan. Verify that early init service
when testing the first complete build. The existing Cuttlefish sample
helper configures a demonstration APEX and does not establish desktop
compatibility. Full compilation and virtual device boot remain unverified.
