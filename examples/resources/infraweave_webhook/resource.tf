variable "webhook_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_webhook" "example" {
  endpoint          = "https://hooks.example.com/events"
  enabled           = true
  retry_on_failure  = true
  secret_wo         = var.webhook_secret
  secret_wo_version = "1"
  stack_id          = "payments"
}
