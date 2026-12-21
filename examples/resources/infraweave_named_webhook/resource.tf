variable "named_webhook_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_named_webhook" "example" {
  enabled           = true
  endpoint          = "https://hooks.example.com/events"
  name              = "deployment-events"
  space_id          = "root"
  labels            = ["environment:production", "team:platform"]
  retry_on_failure  = true
  secret_wo         = var.named_webhook_secret
  secret_wo_version = "1"
}
