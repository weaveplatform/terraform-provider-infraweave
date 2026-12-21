resource "infraweave_mounted_file" "context" {
  relative_path = "config/settings.json"
  content       = base64encode(jsonencode({ region = "eu-west-1" }))
  description   = "Managed by the platform team"
  context_id    = "production"
  write_only    = false
}
