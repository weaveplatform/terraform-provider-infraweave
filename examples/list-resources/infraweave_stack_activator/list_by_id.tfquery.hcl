list "infraweave_stack_activator" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "stack-activator-production"
  }
}
