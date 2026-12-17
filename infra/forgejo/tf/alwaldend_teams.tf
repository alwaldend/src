resource "forgejo_team" "alwaldend_admins" {
  organization_id           = forgejo_organization.alwaldend.id
  name                      = "alwaldend_admins"
  permission                = "admin"
  can_create_org_repo       = true
  description               = "Admins"
  includes_all_repositories = true
  units_map = {
    "repo.code"       = "admin"
    "repo.actions"    = "admin"
    "repo.ext_issues" = "admin"
    "repo.ext_wiki"   = "admin"
    "repo.issues"     = "admin"
    "repo.packages"   = "admin"
    "repo.projects"   = "admin"
    "repo.pulls"      = "admin"
    "repo.releases"   = "admin"
    "repo.wiki"       = "admin"
  }
}

resource "forgejo_team" "alwaldend_devs" {
  organization_id           = forgejo_organization.alwaldend.id
  name                      = "alwaldend_devs"
  permission                = "write"
  description               = "Developers"
  can_create_org_repo       = false
  includes_all_repositories = true
  units_map = {
    "repo.code"     = "write"
    "repo.issues"   = "write"
    "repo.projects" = "write"
    "repo.pulls"    = "write"
    "repo.wiki"     = "write"
  }
}

locals {
  alwaldend_admin_entity_ids = toset(concat(
    tolist(data.vault_identity_group.forgejo_access["admins"].member_entity_ids),
    flatten([for group in data.vault_identity_group.forgejo_admin_members : tolist(group.member_entity_ids)]),
  ))
  alwaldend_admins = {
    for name, entity in local.vault_user_entities : name => entity
    if contains(local.organization.admins, name) || (
      contains(local.alwaldend_admin_entity_ids, entity.entity_id) &&
      anytrue([for alias in entity.aliases : alias.mount_type == "approle"])
    )
  }
  alwaldend_package_writers = {
    for name, entity in local.vault_user_entities : name => entity
    if contains(data.vault_identity_group.forgejo_access["package_writers"].member_entity_ids, entity.entity_id)
  }
}

resource "forgejo_team_member" "alwaldend_admins" {
  for_each = local.alwaldend_admins
  team_id  = forgejo_team.alwaldend_admins.id
  user     = forgejo_user.vault[each.key].login

  lifecycle {
    prevent_destroy = true
    precondition {
      condition     = length(setintersection(toset(keys(local.alwaldend_admins)), toset(local.organization.users))) == 0
      error_message = "Catalog developers must not receive administrator access through Vault groups."
    }
  }
}

resource "forgejo_team_member" "alwaldend_devs" {
  for_each = toset(local.organization.users)
  team_id  = forgejo_team.alwaldend_devs.id
  user     = forgejo_user.vault[each.key].login

  lifecycle {
    prevent_destroy = true
  }
}

resource "forgejo_team" "alwaldend_package_writers" {
  organization_id           = forgejo_organization.alwaldend.id
  name                      = "alwaldend_package_writers"
  permission                = "write"
  can_create_org_repo       = false
  includes_all_repositories = false
  units_map = {
    "repo.packages" = "write"
  }
}

# OIDC can create the service account before Terraform adopts it. Verify the
# live identity without selecting the entire user provisioning graph.
data "forgejo_user" "package_writer" {
  for_each = local.alwaldend_package_writers
  login    = each.key

  lifecycle {
    postcondition {
      condition     = self.source_id == var.vault_oauth_source_id && self.login_name == each.value.entity_id && each.value.metadata.username == each.key
      error_message = "The package writer must use the expected Vault source and entity."
    }
  }
}

resource "forgejo_team_member" "alwaldend_package_writers" {
  for_each = local.alwaldend_package_writers
  team_id  = forgejo_team.alwaldend_package_writers.id
  user     = data.forgejo_user.package_writer[each.key].login
}
