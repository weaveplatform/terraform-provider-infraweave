resource "infraweave_scheduled_task" "example" {
  command  = "terraform version"
  stack_id = "payments"
  every    = ["0 6 * * 1-5"]
  timezone = "Europe/London"
}
