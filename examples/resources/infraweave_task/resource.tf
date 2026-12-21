resource "infraweave_task" "example" {
  command  = "terraform version"
  stack_id = "payments"
  init     = true
  keepers  = { release = "2026.12.1" }

  wait {
    continue_on_state   = ["finished"]
    continue_on_timeout = false
    disabled            = false
  }

  timeouts {
    create = "45m"
  }
}
