list "infraweave_environment_variable" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
    name     = "ENVIRONMENT"
  }
}
