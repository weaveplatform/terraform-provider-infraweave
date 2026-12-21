data "infraweave_stack_aws_role" "module" {
  module_id = "terraform-aws-network"
}

output "stack_aws_role_module_external_id" {
  value = data.infraweave_stack_aws_role.module.external_id
}
