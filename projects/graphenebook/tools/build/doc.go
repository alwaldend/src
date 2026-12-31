// Package main builds GrapheneBook's ARM64 kernel, ramdisk, USB images,
// EFI partition, desktop disk and QEMU companion disk. Bazel supplies
// kernel sources, Android tools, bootloader, images and development keys.
// Inputs stay read-only.
package main
