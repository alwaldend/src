// Package evaluation runs bounded image-generation workloads and owns their
// rental lifecycles, including explicit reuse of retained installations.
// Deployment supplies profiles, the component authentication command and limits.
// Each rental gets a temporary login and a Vault-issued IP certificate independent
// of personal rental state. Retained rentals require explicit release.
package evaluation
