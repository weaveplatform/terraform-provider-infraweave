list "infraweave_scheduled_delete_stack" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "scheduled-delete-stack-production"
  }
}
