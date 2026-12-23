mock_provider "vastai" {}

override_module {
  target  = module.offer
  outputs = { id = 17 }
}

override_resource {
  target = vastai_instance.blender
  values = {
    id           = "91"
    public_ip    = "203.0.113.2"
    ssh_host     = "ssh.example.org"
    ssh_port     = 22001
    mapped_ports = { "22/tcp" = 41234 }
  }
}

run "direct_ssh" {
  command = apply

  assert {
    condition = (
      vastai_instance.blender.offer_id == 17 &&
      startswith(vastai_instance.blender.image, "docker.io/alwaldend/blender:") &&
      vastai_instance.blender.runtype == "ssh_direct" &&
      vastai_instance.blender.wait_for_ip && vastai_instance.blender.wait_for_port == "22/tcp"
    )
    error_message = "Rent the selected offer with the published Blender image and wait for direct SSH."
  }

  assert {
    condition     = output.instance_id == "91" && output.ssh_host == "203.0.113.2" && output.ssh_port == 41234
    error_message = "SSH and SCP must use the direct mapping, not the proxy coordinates."
  }
}
