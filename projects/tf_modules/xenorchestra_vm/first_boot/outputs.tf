output "cloud_config" {
  description = "Persisted bootstrap configuration, including the initial host identity."
  value       = xenorchestra_vm.this.cloud_config
  sensitive   = true
}
