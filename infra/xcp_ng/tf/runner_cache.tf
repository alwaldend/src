locals {
  runner_cache_name = "Runner cache"
  runner_cache_host = "host1.xcp-ng.alwaldend.com"
}

module "runner_cache" {
  source = "../../../projects/tf_modules/xenorchestra_runner_cache"

  url      = var.xoa_url
  insecure = var.xoa_insecure
  host     = local.runner_cache_host
  name     = local.runner_cache_name
  share    = "//nas.alwaldend.com/src_infra_dev_runner_cache"
}

data "xenorchestra_sr" "runner_cache" {
  name_label = local.runner_cache_name
  pool_id    = data.xenorchestra_pool.inventory[local.runner_cache_host].id
  depends_on = [module.runner_cache]
}
