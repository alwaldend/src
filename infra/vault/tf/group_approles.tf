resource "vault_identity_group" "approles" {
  name = "approles"
  type = "internal"
  policies = [
    vault_policy.tf_token.name,
    vault_policy.pki_server.name,
  ]
  member_entity_ids = [
    data.vault_identity_entity.src_infra_download.entity_id,
    module.src_infra_dc1_consul1_approle.entity_id,
    module.src_infra_dc1_forgejo1_approle.entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_dev"].entity_id,
    module.src_infra_local_inference_approle.entity_id,
    module.src_infra_dc1_pve1_approle.entity_id,
    module.src_infra_dc1_router1_approle.entity_id,
    module.src_infra_dc1_vault_approle.entity_id,
    module.src_infra_dns_approle.entity_id,
    module.src_infra_yandex_cloud_org1_approle.entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_harbor"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_flux"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_flux_git"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_flux_cluster"].entity_id,
    module.src_infra_threexui_approle.entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_ingress"].entity_id,
    module.src_infra_openhands.entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_airflow"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_grafana"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_llama"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_mlflow"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_opencanary"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_static_site"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_victoria_metrics"].entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_vllm"].entity_id,
    module.src_infra_xcp_ng_approle.entity_id,
    module.src_third_party_approle.entity_id,
    module.src_projects_alwaldend_com_approle.entity_id,
    module.users_simeonwarren_approle.entity_id,
  ]
  metadata = {
    comment = "All approles"
  }
}
