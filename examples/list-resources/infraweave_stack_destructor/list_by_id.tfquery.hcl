list "infraweave_stack_destructor" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "stack-destructor-production"
  }
}
