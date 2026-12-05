variable "image_signed_url" {
  type        = string
  description = "Signed url for the image"
  sensitive   = true
}

variable "wg_public_keys" {
  type        = map(string)
  description = "Wireguard public keys"
}

variable "wg_preshared_keys" {
  type        = map(string)
  description = "Wireguard preshared keys"
  sensitive   = true
}

variable "wg_private_keys" {
  type        = map(string)
  description = "Wireguard interface private keys"
  sensitive   = true
}

variable "folder_id" {
  type        = string
  description = "Yandex Cloud folder id"
}

variable "cloud_init" {
  type        = string
  description = "Cloud-init configuration for Yandex ingress guests."
}

variable "ingress_hosts" {
  type = map(object({
    wg_ip = string
  }))
  description = "Public ingress host inventory keyed by hostname."
}
