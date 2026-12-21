data "infraweave_scheduled_delete_stack" "example" {
  scheduled_delete_stack_id = "payments/weekday"
}

output "scheduled_delete_stack_example_id" {
  value = data.infraweave_scheduled_delete_stack.example.id
}
