data "infraweave_aws_integration_attachment" "stack" {
  integration_id = "production-cloud"
  stack_id       = "payments"
}

output "aws_integration_attachment_stack_attachment_id" {
  value = data.infraweave_aws_integration_attachment.stack.attachment_id
}
