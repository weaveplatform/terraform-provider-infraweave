variable "audit_trail_webhook_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_audit_trail_webhook" "example" {
  enabled           = true
  endpoint          = "https://hooks.example.com/events"
  custom_headers    = { X-Environment = "production" }
  include_runs      = true
  retry_on_failure  = true
  secret_wo         = var.audit_trail_webhook_secret
  secret_wo_version = "1"
}
