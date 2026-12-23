locals {
  rental_members = toset(["src_infra_blender", "src_infra_image_gen", "src_infra_llama", "src_infra_vllm"])
  # Retain exact delivery grants only until the team root deletes old keys.
  retiring_members = toset([])
}

data "vault_identity_entity" "rental" {
  for_each    = local.rental_members
  entity_name = each.key
}

# Direct membership authorizes a full-access alwaldend team API key.
resource "vault_identity_group" "vastai_alwaldend_rentals" {
  name              = module.members.group_name
  type              = "internal"
  member_entity_ids = [for entity in data.vault_identity_entity.rental : entity.entity_id]
}
