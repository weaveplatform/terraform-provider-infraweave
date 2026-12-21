data "infraweave_aws_integration_attachment_external_id" "stack" {
  integration_id = "production-cloud"
  read           = true
  write          = true
  stack_id       = "payments"
}

output "aws_integration_attachment_external_id_stack_external_id" {
  value = data.infraweave_aws_integration_attachment_external_id.stack.external_id
}
