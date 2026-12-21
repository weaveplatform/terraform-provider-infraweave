resource "infraweave_mounted_file" "module" {
  relative_path = "config/settings.json"
  content       = base64encode(jsonencode({ region = "eu-west-1" }))
  description   = "Managed by the platform team"
  module_id     = "terraform-aws-network"
  write_only    = false
}
