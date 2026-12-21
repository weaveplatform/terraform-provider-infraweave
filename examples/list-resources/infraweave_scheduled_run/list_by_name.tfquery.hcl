list "infraweave_scheduled_run" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    stack_id = "payments"
    name     = "platform-scheduled-run"
  }
}
