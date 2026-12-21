data "infraweave_stack" "example" {
  stack_id = "payments"
}

output "stack_example_name" {
  value = data.infraweave_stack.example.name
}
