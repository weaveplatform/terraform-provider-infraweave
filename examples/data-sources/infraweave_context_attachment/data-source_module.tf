data "infraweave_context_attachment" "module" {
  context_id = "production"
  module_id  = "terraform-aws-network"
}

output "context_attachment_module_id" {
  value = data.infraweave_context_attachment.module.id
}
