list "infraweave_scheduled_run" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "scheduled-run-production"
  }
}
