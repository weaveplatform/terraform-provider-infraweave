data "infraweave_environment_variable" "module" {
  name      = "ENVIRONMENT"
  module_id = "terraform-aws-network"
}

output "environment_variable_module_checksum" {
  value = data.infraweave_environment_variable.module.checksum
}
