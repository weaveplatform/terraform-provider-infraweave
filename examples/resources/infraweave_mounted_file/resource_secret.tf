variable "credentials_json" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_mounted_file" "secret" {
  relative_path      = "config/credentials.json"
  stack_id           = "payments"
  description        = "Managed by the platform team"
  content_wo         = base64encode(var.credentials_json)
  content_wo_version = "1"
}
