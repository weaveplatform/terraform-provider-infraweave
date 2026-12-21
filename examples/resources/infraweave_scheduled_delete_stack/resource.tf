# This schedules stack deletion for 2030-01-01 UTC.
resource "infraweave_scheduled_delete_stack" "example" {
  at               = 1893456000
  stack_id         = "payments"
  delete_resources = false
}
