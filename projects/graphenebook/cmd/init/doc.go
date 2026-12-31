// Package main runs GrapheneBook's diagnostic initramfs as Linux PID 1.
// It probes Binder and reads board and storage information from sysfs,
// then requests a restart after 20 seconds. It never opens a block device.
package main
