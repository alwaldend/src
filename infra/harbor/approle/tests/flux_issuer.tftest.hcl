mock_provider "vault" {}

run "read_only_public_flux_issuer" {
  command = plan

  assert {
    condition = jsondecode(vault_policy.flux_issuer.policy) == {
      path = {
        "secrets/data/alwaldend.com/vault1/approles/src_infra_flux/kubernetes-issuer" = {
          capabilities = ["read"]
        }
      }
    }
    error_message = "Harbor setup may only read the public Flux issuer record."
  }
}
