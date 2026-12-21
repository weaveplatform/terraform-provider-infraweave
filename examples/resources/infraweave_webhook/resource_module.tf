variable "module_module_webhook_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_webhook" "module" {
  endpoint          = "https://hooks.example.com/events"
  enabled           = true
  retry_on_failure  = true
  secret_wo         = var.module_module_webhook_secret
  secret_wo_version = "1"
  module_id         = "terraform-aws-network"
}
