list "infraweave_named_webhook" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "deployment-events"
  }
}
