list "infraweave_webhook" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "webhook-production"
  }
}
