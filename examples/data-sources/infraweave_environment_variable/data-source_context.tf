data "infraweave_environment_variable" "context" {
  name       = "ENVIRONMENT"
  context_id = "production"
}

output "environment_variable_context_checksum" {
  value = data.infraweave_environment_variable.context.checksum
}
