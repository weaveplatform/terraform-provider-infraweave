resource "infraweave_stack_dependency" "example" {
  depends_on_stack_id = "network"
  stack_id            = "payments"
  trigger_always      = true
}
