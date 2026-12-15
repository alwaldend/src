locals {
  buckets = jsondecode(file("${path.module}/../cmd/server/buckets.json"))
}

resource "yandex_iam_service_account" "guest" {
  name = "${local.name}-guest"
}

# Content holds only public site files, so it needs no KMS key.
resource "yandex_storage_bucket" "content" {
  bucket        = local.buckets.content
  force_destroy = false

  anonymous_access_flags {
    read        = false
    list        = false
    config_read = false
  }

  lifecycle { prevent_destroy = true }
}

resource "yandex_storage_bucket_grant" "content" {
  bucket = yandex_storage_bucket.content.bucket

  grant {
    type        = "CanonicalUser"
    id          = yandex_iam_service_account.guest.id
    permissions = ["READ"]
  }
}

resource "yandex_kms_symmetric_key" "acme" {
  name              = "${local.name}-acme"
  folder_id         = var.folder_id
  default_algorithm = "AES_128"
  rotation_period   = "8760h"

  lifecycle { prevent_destroy = true }
}

resource "yandex_kms_symmetric_key_iam_member" "guest" {
  symmetric_key_id = yandex_kms_symmetric_key.acme.id
  role             = "kms.keys.encrypterDecrypter"
  member           = "serviceAccount:${yandex_iam_service_account.guest.id}"
}

resource "yandex_storage_bucket" "state" {
  bucket        = local.buckets.state
  force_destroy = false

  depends_on = [yandex_kms_symmetric_key_iam_member.guest]

  anonymous_access_flags {
    read        = false
    list        = false
    config_read = false
  }

  server_side_encryption_configuration {
    rule {
      apply_server_side_encryption_by_default {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = yandex_kms_symmetric_key.acme.id
      }
    }
  }

  lifecycle { prevent_destroy = true }
}

resource "yandex_storage_bucket_grant" "state" {
  bucket = yandex_storage_bucket.state.bucket

  grant {
    type        = "CanonicalUser"
    id          = yandex_iam_service_account.guest.id
    permissions = ["READ", "WRITE"]
  }
}

resource "yandex_kms_symmetric_key" "config" {
  name              = "${local.name}-config"
  folder_id         = var.folder_id
  default_algorithm = "AES_128"
  rotation_period   = "8760h"

  lifecycle { prevent_destroy = true }
}

resource "yandex_kms_symmetric_key_iam_member" "config_reader" {
  symmetric_key_id = yandex_kms_symmetric_key.config.id
  role             = "kms.keys.decrypter"
  member           = "serviceAccount:${yandex_iam_service_account.guest.id}"
}

resource "yandex_storage_bucket" "config" {
  bucket        = local.buckets.config
  force_destroy = false

  depends_on = [yandex_kms_symmetric_key_iam_member.config_reader]

  anonymous_access_flags {
    read        = false
    list        = false
    config_read = false
  }

  versioning {
    enabled = true
  }

  server_side_encryption_configuration {
    rule {
      apply_server_side_encryption_by_default {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = yandex_kms_symmetric_key.config.id
      }
    }
  }

  lifecycle { prevent_destroy = true }
}

resource "yandex_storage_bucket_grant" "config" {
  bucket = yandex_storage_bucket.config.bucket

  grant {
    type        = "CanonicalUser"
    id          = yandex_iam_service_account.guest.id
    permissions = ["READ"]
  }
}
