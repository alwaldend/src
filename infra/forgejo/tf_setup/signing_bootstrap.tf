module "signing_key" {
  source = "../../../projects/tf_modules/forgejo_signing_key"

  mount = local.signing_key_mount
  path  = local.signing_key_path
}
