output "vm_ids" {
  description = "Xen Orchestra VM IDs keyed by node."
  value       = { for key, vm in module.node : key => vm.id }
}

output "kubernetes_ca" {
  description = "Public CA certificate for clients that verify the Kubernetes API."
  value       = nonsensitive(local.kubernetes_ca)
}

output "flux_username" {
  description = "Authenticated User subject for namespace RoleBindings, or null when Flux trust is disabled."
  value       = var.flux_disabled ? null : "${local.flux_prefix}${local.flux_subject}"
}
