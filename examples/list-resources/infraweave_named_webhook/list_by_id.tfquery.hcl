list "infraweave_named_webhook" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "named-webhook-production"
  }
}
