mock_provider "docker" {}

run "configured_repositories" {
  command = plan

  assert {
    condition = {
      for key, repo in docker_hub_repository.repositories : key => {
        image    = "${repo.namespace}/${repo.name}"
        private  = repo.private
        summary  = repo.description
        overview = repo.full_description
      }
      } == {
      for name, config in jsondecode(file("${path.module}/../config.json")).repositories : name => {
        image    = "alwaldend/${name}"
        private  = try(config.private, false)
        summary  = try(config.description, tostring(null))
        overview = try(config.full_description, tostring(null))
      }
    }
    error_message = "Plan exactly the configured alwaldend repositories with their descriptions and public visibility by default."
  }
}
