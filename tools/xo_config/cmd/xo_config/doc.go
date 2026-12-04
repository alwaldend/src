// Package main provides scoped XO configuration and bootstrap commands for
// provider gaps, read-only inventory discovery, and local VHD conversion.
// Credentials arrive at the command boundary through the environment and are
// excluded from diagnostics. VM provisioning and boot deployment share a scoped Vault lock.
package main
