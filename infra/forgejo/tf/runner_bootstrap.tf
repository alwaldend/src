module "runner_registration" {
  source = "../../../projects/tf_modules/forgejo_runner_registration"

  registrations = local.runner_registrations
}

moved {
  from = terraform_data.runners
  to   = module.runner_registration.terraform_data.runners
}
