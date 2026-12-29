// Package main publishes desktop entries from labeled PodTemplates in the
// session's namespace. Activating an idle app submits its template as a Job.
// The readiness probe checks the local Wayland listener without API access.
// Kubernetes owns the application process and its cleanup.
package main
