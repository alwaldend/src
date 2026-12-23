mock_provider "vault" {}

override_data {
  target = data.vault_identity_entity.rental["src_infra_image_gen"]
  values = { entity_id = "one" }
}

override_data {
  target = data.vault_identity_entity.rental["src_infra_llama"]
  values = { entity_id = "two" }
}

override_data {
  target = data.vault_identity_entity.rental["src_infra_vllm"]
  values = { entity_id = "three" }
}

override_data {
  target = data.vault_identity_entity.rental["src_infra_blender"]
  values = { entity_id = "four" }
}

run "restrict_delivery" {
  command = plan

  assert {
    condition     = strcontains(vault_policy.delivery["blender"].policy, "secrets/data/alwaldend.com/vault1/approles/src_infra_blender/vastai") && strcontains(vault_policy.members.policy, "identity/entity/id/four")
    error_message = "The issuer must resolve the Blender identity and deliver its dedicated key."
  }
  assert {
    condition     = vault_identity_group.vastai_alwaldend_rentals.name == "src_infra_vastai_alwaldend_rentals" && toset(vault_identity_group.vastai_alwaldend_rentals.member_entity_ids) == toset(["one", "two", "three", "four"])
    error_message = "The issuer root must bootstrap the rental group from existing consumer identities."
  }
  assert {
    condition     = keys(vault_policy.delivery) == ["blender", "image_gen", "llama", "vllm"] && vault_policy.delivery["llama"].name == "src_infra_vastai_llama_delivery"
    error_message = "Generate exactly one scoped delivery policy for each direct member."
  }
  assert {
    condition     = strcontains(vault_policy.delivery["vllm"].policy, "secrets/data/alwaldend.com/vault1/approles/src_infra_vllm/vastai") && strcontains(vault_policy.members.policy, "identity/entity/id/three")
    error_message = "The issuer must resolve the vLLM identity and deliver its key to the vLLM entry."
  }
  assert {
    condition = trimspace(vault_policy.delivery["llama"].policy) == trimspace(<<-EOT
      path "secrets/data/alwaldend.com/vault1/approles/src_infra_llama/vastai" {
        capabilities = ["create", "read", "update", "delete"]
      }
      path "secrets/metadata/alwaldend.com/vault1/approles/src_infra_llama/vastai" {
        capabilities = ["read", "delete"]
      }
    EOT
    )
    error_message = "The issuer must have access only to the member's exact Vast.ai entry."
  }
  assert {
    condition     = strcontains(vault_policy.members.policy, "identity/group/name/src_infra_vastai_alwaldend_rentals") && strcontains(vault_policy.members.policy, "identity/entity/id/one") && strcontains(vault_policy.members.policy, "identity/entity/id/two") && !strcontains(vault_policy.members.policy, "*") && strcontains(vault_policy.vastai_host_metadata.policy, "identity/entity/name/simeonwarrenbot")
    error_message = "Allow the rental group, direct members and existing SSH metadata lookup only."
  }
}
