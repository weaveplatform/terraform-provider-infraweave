data "infraweave_azure_integration_attachment" "module" {
  integration_id = "production-cloud"
  module_id      = "terraform-aws-network"
}

output "azure_integration_attachment_module_attachment_id" {
  value = data.infraweave_azure_integration_attachment.module.attachment_id
}
