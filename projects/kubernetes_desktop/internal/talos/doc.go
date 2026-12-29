// Package talos generates a private NoCloud seed and matching host credentials
// for one disposable guest, then bootstraps its control plane over loopback.
// It serves the desktop images on the guest mirror's loopback port. The launcher
// owns the session directory and removes it when the guest exits.
package talos
