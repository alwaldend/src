// Package main prepares the RAM-backed Android volumes before first-stage init.
// It binds the two EFI-loaded images read-only and replaces itself with Android
// init as PID 1. Android owns the mounts and the remainder of the boot.
package main
