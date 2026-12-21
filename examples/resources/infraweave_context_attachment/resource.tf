resource "infraweave_context_attachment" "example" {
  context_id = "production"
  priority   = 10
  stack_id   = "payments"
}
