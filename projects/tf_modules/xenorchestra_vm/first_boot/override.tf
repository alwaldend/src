resource "xenorchestra_vm" "this" {
  lifecycle {
    ignore_changes = [cloud_config]
  }
}
