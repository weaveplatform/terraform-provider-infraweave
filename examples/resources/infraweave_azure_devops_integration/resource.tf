variable "azure_devops_integration_personal_access_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_azure_devops_integration" "example" {
  name                             = "platform-azure-devops-integration"
  organization_url                 = "https://dev.azure.com/example"
  accessible_projects              = ["payments", "network"]
  description                      = "Managed by the platform team"
  is_default                       = false
  labels                           = ["environment:production", "team:platform"]
  space_id                         = "production"
  use_git_checkout                 = true
  vcs_checks                       = "AGGREGATED"
  user_facing_host                 = "https://dev.azure.com/example"
  personal_access_token_wo         = var.azure_devops_integration_personal_access_token
  personal_access_token_wo_version = 1
}
