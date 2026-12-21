variable "named_webhook_secret_header_value" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_named_webhook_secret_header" "example" {
  key              = "X-Webhook-Key"
  webhook_id       = "deployment-events"
  value_wo         = var.named_webhook_secret_header_value
  value_wo_version = "1"
}
