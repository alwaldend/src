// Package main manages one disposable Talos VM and its private client files.
// A connected launch bootstraps Kubernetes and applies the dev Kustomization.
// The deploy command reuses that session until the guest exits.
package main
