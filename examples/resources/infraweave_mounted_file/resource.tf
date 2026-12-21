resource "infraweave_mounted_file" "example" {
  relative_path = "config/settings.json"
  content       = base64encode(jsonencode({ region = "eu-west-1" }))
  description   = "Managed by the platform team"
  stack_id      = "payments"
  write_only    = false
}
