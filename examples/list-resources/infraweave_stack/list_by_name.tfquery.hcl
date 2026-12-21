list "infraweave_stack" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "payments-production"
  }
}
