list "infraweave_environment_variable" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "stack/payments/ENVIRONMENT"
  }
}
