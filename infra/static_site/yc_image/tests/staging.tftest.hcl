mock_provider "yandex" {
  mock_resource "yandex_kms_symmetric_key" {
    override_during = plan
    defaults = {
      id = "fixture-staging-key"
    }
  }
}

variables {
  folder_id   = "fixture-folder"
  bucket_name = "fixture-image-staging"
}

run "private_transfer_bucket" {
  command = plan

  assert {
    condition = (
      yandex_storage_bucket.staging.bucket == "fixture-image-staging" &&
      yandex_storage_bucket.staging.folder_id == "fixture-folder" &&
      yandex_storage_bucket.staging.max_size == 10737418240 &&
      !yandex_storage_bucket.staging.force_destroy
    )
    error_message = "Use the publisher's folder and bucket with a 10 GiB limit and no forced deletion."
  }

  assert {
    condition = (
      !one(yandex_storage_bucket.staging.anonymous_access_flags).read &&
      !one(yandex_storage_bucket.staging.anonymous_access_flags).list &&
      !one(yandex_storage_bucket.staging.anonymous_access_flags).config_read
    )
    error_message = "Anonymous clients must have no access to disks, listings or bucket settings."
  }

  assert {
    condition = (
      yandex_kms_symmetric_key.images.folder_id == "fixture-folder" &&
      try(yandex_storage_bucket.staging.server_side_encryption_configuration[0].rule[0].apply_server_side_encryption_by_default[0], null) == {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = "fixture-staging-key"
      }
    )
    error_message = "Encrypt every staged disk by default with the staging KMS key."
  }

  assert {
    condition = (
      one(yandex_storage_bucket.staging.lifecycle_rule).enabled &&
      one(one(yandex_storage_bucket.staging.lifecycle_rule).expiration).days == 1 &&
      one(yandex_storage_bucket.staging.lifecycle_rule).abort_incomplete_multipart_upload_days == 1
    )
    error_message = "Expire staged disks and abort incomplete uploads after one day."
  }
}
