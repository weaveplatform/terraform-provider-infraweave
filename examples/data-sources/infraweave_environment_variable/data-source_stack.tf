data "infraweave_environment_variable" "stack" {
  name     = "ENVIRONMENT"
  stack_id = "payments"
}

output "environment_variable_stack_checksum" {
  value = data.infraweave_environment_variable.stack.checksum
}
