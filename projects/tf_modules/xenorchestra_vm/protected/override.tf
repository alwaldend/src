resource "xenorchestra_vm" "this" {
  lifecycle {
    prevent_destroy = true
  }
}
