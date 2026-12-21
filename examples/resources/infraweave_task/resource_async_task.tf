resource "infraweave_task" "async_task" {
  command  = "echo \"maintenance started\""
  stack_id = "payments"
  init     = false
  keepers  = { release = "2026.12.1" }

  wait {
    disabled = true
  }
}
