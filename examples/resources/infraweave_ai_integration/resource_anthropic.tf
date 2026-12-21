variable "anthropic_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_ai_integration" "anthropic" {
  name        = "platform-anthropic"
  description = "Managed by the platform team"
  enabled     = true
  labels      = ["environment:production", "team:platform"]
  space_id    = "production"
  models      = ["claude-sonnet-4-5"]

  anthropic {
    base_url           = "https://api.anthropic.com"
    api_key_wo         = var.anthropic_api_key
    api_key_wo_version = "1"
  }
}
