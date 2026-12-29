// Package talos generates a private NoCloud seed and matching host credentials
// for one disposable guest, then bootstraps its control plane over loopback.
// The launcher owns the session directory and removes it when the guest exits.
package talos
