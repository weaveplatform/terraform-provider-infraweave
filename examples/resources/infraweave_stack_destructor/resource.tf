# Keep destruction disabled until the stack is ready for teardown.
resource "infraweave_stack_destructor" "example" {
  stack_id     = "payments"
  deactivated  = true
  discard_runs = false

  timeouts {
    delete = "1h"
  }
}
