## 1. Kernel source

- [x] 1.1 Generate the kernel lock, remove the Git pin and document refresh.
- [x] 1.2 Verify lazy fetching, lock freshness and the built kernel.

## Verification

Two lock updates produced identical XML for the single common kernel project.
Both lock freshness tests passed and the 1,062-project platform lock stayed
unchanged. In fresh Bazel output bases, unrelated targets fetched neither
the old Git source nor the replacement kernel repository. Each direct source
target reused its shared repository contents and built again with `--nofetch`.

The ARM64 build used the verified Android checkout for tools and the new
Repo checkout for sources. The image test and a repeat build with fetching
disabled passed. Compared with the prior image, only the 20-byte GNU build
ID changed. QEMU ARM64 reached PID 1, opened Binder and powered off with the
same two debugfs warnings. Hardware remains untested.
