output "vm_ids" {
  description = "Xen Orchestra VM IDs keyed by node."
  value       = { for key, vm in module.node : key => vm.id }
}
