// Package main builds GrapheneBook's EFI System Partition and raw GPT disk.
// Bazel supplies the pinned tools, bootloader and desktop images. The disk
// builder expands sparse images in private scratch space, leaving inputs intact.
package main
