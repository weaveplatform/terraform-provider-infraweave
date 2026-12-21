resource "infraweave_environment_variable" "module" {
  name        = "ENVIRONMENT"
  value       = "production"
  description = "Managed by the platform team"
  module_id   = "terraform-aws-network"
  write_only  = false
}
