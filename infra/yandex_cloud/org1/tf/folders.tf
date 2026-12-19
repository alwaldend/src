locals {
  folder_entities = setunion(
    toset([for entity in data.vault_identity_entity.approles_entities : entity.entity_name]),
    toset([
      data.vault_identity_entity.images.entity_name,
      data.vault_identity_entity.repo_bucket.entity_name,
    ]),
  )
}

# These identities do not need the general group's PKI and child token policies.
data "vault_identity_entity" "images" {
  entity_name = "src_infra_images"
}

data "vault_identity_entity" "repo_bucket" {
  entity_name = "src_infra_repo_bucket"
}

data "vault_identity_group" "approles" {
  group_name = "approles"
}

data "vault_identity_entity" "approles_entities" {
  for_each  = { for id in data.vault_identity_group.approles.member_entity_ids : id => "" }
  entity_id = each.key
}

module "approle_folders" {
  for_each    = local.folder_entities
  source      = "../../../../projects/tf_modules/yc_folder"
  name        = replace(each.key, "_", "-")
  secret_name = format("yandex.cloud/org1/folders/%s", replace(each.key, "_", "-"))
  cloud_id    = var.cloud_id
}
