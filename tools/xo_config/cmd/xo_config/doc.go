// Package main provides scoped XO configuration and bootstrap commands for
// provider gaps, read-only inventory discovery, and local VHD conversion.
// Credentials arrive at the command boundary through the environment and are
// excluded from diagnostics. Image publication and VM reconciliation share a scoped Vault lock.
package main
