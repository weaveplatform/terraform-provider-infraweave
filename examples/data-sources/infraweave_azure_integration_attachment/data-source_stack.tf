data "infraweave_azure_integration_attachment" "stack" {
  integration_id = "production-cloud"
  stack_id       = "payments"
}

output "azure_integration_attachment_stack_attachment_id" {
  value = data.infraweave_azure_integration_attachment.stack.attachment_id
}
