list "infraweave_named_webhook_secret_header" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    webhook_id = "deployment-events"
    id         = "named-webhook-secret-header-production"
  }
}
