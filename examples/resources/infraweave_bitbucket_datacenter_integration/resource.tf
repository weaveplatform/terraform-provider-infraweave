variable "bitbucket_datacenter_integration_access_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_bitbucket_datacenter_integration" "example" {
  api_host                = "https://git.example.com"
  is_default              = false
  name                    = "platform-bitbucket-datacenter-integration"
  user_facing_host        = "https://git.example.com"
  username                = "operator"
  description             = "Managed by the platform team"
  labels                  = ["environment:production", "team:platform"]
  space_id                = "production"
  use_git_checkout        = true
  vcs_checks              = "AGGREGATED"
  access_token_wo         = var.bitbucket_datacenter_integration_access_token
  access_token_wo_version = "1"
}
