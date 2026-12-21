variable "openai_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_ai_integration" "example" {
  name        = "platform-openai"
  description = "Managed by the platform team"
  enabled     = true
  labels      = ["environment:production", "team:platform"]
  space_id    = "production"
  models      = ["gpt-4o"]

  openai {
    base_url           = "https://api.openai.com/v1"
    api_key_wo         = var.openai_api_key
    api_key_wo_version = "1"
  }
}
