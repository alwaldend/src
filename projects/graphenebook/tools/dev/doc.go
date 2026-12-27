// Package main launches a disposable GrapheneBook development desktop.
// It stages Bazel outputs, isolates the device and its network, and provisions
// the guest before handing control to an interactive client. It supervises
// the optional network helpers and removes session data on exit.
package main
