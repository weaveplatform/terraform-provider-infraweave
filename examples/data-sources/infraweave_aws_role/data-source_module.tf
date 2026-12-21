data "infraweave_aws_role" "module" {
  module_id = "terraform-aws-network"
}

output "aws_role_module_external_id" {
  value = data.infraweave_aws_role.module.external_id
}
