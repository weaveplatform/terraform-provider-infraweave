list "infraweave_named_webhook_secret_header" "by_webhook_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    webhook_id = "deployment-events"
  }
}
