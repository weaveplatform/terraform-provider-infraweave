list "infraweave_stack" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "payments-production"
  }
}
