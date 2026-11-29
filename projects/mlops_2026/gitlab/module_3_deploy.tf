resource "tls_private_key" "module_3_deploy" {
  algorithm = "ED25519"
}

resource "vault_kv_secret_v2" "module_3_deploy" {
  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_projects_mlops_2026_gitlab/module_3/deploy_ssh"
  data_json = sensitive(jsonencode({
    private_key = tls_private_key.module_3_deploy.private_key_openssh
    public_key  = trimspace(tls_private_key.module_3_deploy.public_key_openssh)
  }))
}

resource "gitlab_project_variable" "module_3_deploy_key" {
  project           = gitlab_project.module_3.id
  key               = "MODULE_3_DEPLOY_SSH_KEY"
  value             = sensitive(base64encode(tls_private_key.module_3_deploy.private_key_openssh))
  variable_type     = "env_var"
  environment_scope = "module-3"
  raw               = true
  masked            = true
  hidden            = true
  protected         = true
}

resource "gitlab_project_variable" "module_3_deploy_target" {
  for_each = {
    MODULE_3_DEPLOY_HOST = "89.169.132.68"
    MODULE_3_DEPLOY_USER = "ubuntu"
    # Pinned ED25519 host key supplied with the VM access details.
    MODULE_3_DEPLOY_HOST_KEY = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKSx8Rnc7M/6lxhA5TrpXKCnfhlfe1AVtoU2blgancjq"
  }

  project           = gitlab_project.module_3.id
  key               = each.key
  value             = each.value
  variable_type     = "env_var"
  environment_scope = "module-3"
  raw               = true
  protected         = true
}
