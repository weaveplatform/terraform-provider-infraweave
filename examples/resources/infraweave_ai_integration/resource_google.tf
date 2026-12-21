variable "google_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_ai_integration" "google" {
  name        = "platform-google"
  description = "Managed by the platform team"
  enabled     = true
  labels      = ["environment:production", "team:platform"]
  space_id    = "production"
  models      = ["gemini-2.5-pro"]

  google {
    base_url           = "https://generativelanguage.googleapis.com"
    api_key_wo         = var.google_api_key
    api_key_wo_version = "1"
  }
}
