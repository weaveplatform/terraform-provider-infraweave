resource "infraweave_environment_variable" "example" {
  name        = "ENVIRONMENT"
  value       = "production"
  description = "Managed by the platform team"
  stack_id    = "payments"
  write_only  = false
}
