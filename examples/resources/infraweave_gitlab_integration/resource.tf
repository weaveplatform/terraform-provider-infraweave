variable "gitlab_integration_private_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_gitlab_integration" "example" {
  api_host                 = "https://git.example.com"
  name                     = "platform-gitlab-integration"
  user_facing_host         = "https://git.example.com"
  description              = "Managed by the platform team"
  is_default               = false
  labels                   = ["environment:production", "team:platform"]
  space_id                 = "production"
  use_git_checkout         = true
  vcs_checks               = "AGGREGATED"
  private_token_wo         = var.gitlab_integration_private_token
  private_token_wo_version = "1"
}
