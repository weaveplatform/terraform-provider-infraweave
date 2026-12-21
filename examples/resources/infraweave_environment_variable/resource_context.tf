resource "infraweave_environment_variable" "context" {
  name        = "ENVIRONMENT"
  value       = "production"
  description = "Managed by the platform team"
  context_id  = "production"
  write_only  = false
}
