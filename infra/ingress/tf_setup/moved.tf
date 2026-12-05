moved {
  from = yandex_vpc_address.vpc
  to   = module.yc.yandex_vpc_address.vpc
}

moved {
  from = yandex_compute_image.vpc
  to   = module.yc.yandex_compute_image.vpc
}

moved {
  from = yandex_vpc_network.vpc
  to   = module.yc.yandex_vpc_network.vpc
}

moved {
  from = yandex_vpc_subnet.vpc
  to   = module.yc.yandex_vpc_subnet.vpc
}

moved {
  from = yandex_kms_symmetric_key.vpc
  to   = module.yc.yandex_kms_symmetric_key.vpc
}

moved {
  from = yandex_compute_disk.vpc
  to   = module.yc.yandex_compute_disk.vpc
}

moved {
  from = yandex_compute_instance.vpc
  to   = module.yc.yandex_compute_instance.vpc
}

moved {
  from = routeros_interface_wireguard.vpc
  to   = module.yc.routeros_interface_wireguard.vpc
}

moved {
  from = routeros_ip_address.vpc
  to   = module.yc.routeros_ip_address.vpc
}

moved {
  from = routeros_interface_list_member.vpc
  to   = module.yc.routeros_interface_list_member.vpc
}

moved {
  from = routeros_interface_wireguard_peer.vpc
  to   = module.yc.routeros_interface_wireguard_peer.vpc
}
