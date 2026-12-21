data "infraweave_context_attachment" "stack" {
  context_id = "production"
  stack_id   = "payments"
}

output "context_attachment_stack_id" {
  value = data.infraweave_context_attachment.stack.id
}
