variable "folder_id" {
  type        = string
  description = "Yandex Cloud folder id"
}

variable "cloud_id" {
  type        = string
  description = "Yandex Cloud cloud id"
}

variable "service_account_id" {
  type        = string
  description = "Yandex Cloud service_account_id"
}

variable "bucket_name" {
  type        = string
  description = "Images publishing bucket shared with Packer"
}
