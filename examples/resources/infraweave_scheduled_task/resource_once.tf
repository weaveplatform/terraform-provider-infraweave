resource "infraweave_scheduled_task" "once" {
  command  = "terraform version"
  stack_id = "payments"
  at       = 1893456000
}
