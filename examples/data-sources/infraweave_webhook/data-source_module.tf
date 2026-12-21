data "infraweave_webhook" "module" {
  webhook_id = "deployment-events"
  module_id  = "terraform-aws-network"
}

output "webhook_module_endpoint" {
  value = data.infraweave_webhook.module.endpoint
}
