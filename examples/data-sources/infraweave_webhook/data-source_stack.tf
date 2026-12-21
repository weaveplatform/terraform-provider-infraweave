data "infraweave_webhook" "stack" {
  webhook_id = "deployment-events"
  stack_id   = "payments"
}

output "webhook_stack_endpoint" {
  value = data.infraweave_webhook.stack.endpoint
}
