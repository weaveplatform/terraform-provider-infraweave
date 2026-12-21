list "infraweave_scheduled_delete_stack" "by_stack_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
  }
}
