resource "xenorchestra_vm" "this" {
  lifecycle {
    ignore_changes = [template, cloud_config]
  }
}
