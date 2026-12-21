list "infraweave_stack_dependency_reference" "by_stack_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
  }
}
