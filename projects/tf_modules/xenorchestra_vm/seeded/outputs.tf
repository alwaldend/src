output "template" {
  description = "Template used to create the guest, independent of later inventory changes."
  value       = xenorchestra_vm.this.template
}
