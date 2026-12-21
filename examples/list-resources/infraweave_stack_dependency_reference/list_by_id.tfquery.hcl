list "infraweave_stack_dependency_reference" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "stack-dependency-reference-production"
  }
}
