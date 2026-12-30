run "render_local_config_map" {
  command = plan

  assert {
    condition     = jsondecode(one(values(data.kustomization_build.fixture.manifests))).metadata.name == "offline-settings"
    error_message = "The provider did not apply the local Kustomization's name prefix."
  }
}
