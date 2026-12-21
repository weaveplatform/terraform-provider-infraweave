list "infraweave_environment_variable" "by_stack_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
  }
}
