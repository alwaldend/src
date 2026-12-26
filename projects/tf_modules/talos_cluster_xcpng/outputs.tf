output "vm_ids" {
  description = "Xen Orchestra VM IDs keyed by node."
  value       = { for key, vm in module.node : key => vm.id }
}

output "kubernetes_ca" {
  description = "Public CA certificate for clients that verify the Kubernetes API."
  value       = nonsensitive(local.kubernetes_ca)
}

output "flux_username" {
  description = "Mapped Flux Kubernetes user, or null when Flux trust is disabled."
  value       = local.flux_username
}
