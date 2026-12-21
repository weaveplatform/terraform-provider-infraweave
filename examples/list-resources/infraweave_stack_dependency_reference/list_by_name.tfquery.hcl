list "infraweave_stack_dependency_reference" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
    name     = "network_id"
  }
}
