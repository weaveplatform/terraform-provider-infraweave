data "infraweave_aws_integration_attachment_external_id" "module" {
  integration_id = "production-cloud"
  read           = true
  write          = true
  module_id      = "terraform-aws-network"
}

output "aws_integration_attachment_external_id_module_external_id" {
  value = data.infraweave_aws_integration_attachment_external_id.module.external_id
}
