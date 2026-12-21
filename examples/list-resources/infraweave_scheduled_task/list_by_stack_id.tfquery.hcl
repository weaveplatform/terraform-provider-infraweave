list "infraweave_scheduled_task" "by_stack_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
  }
}
