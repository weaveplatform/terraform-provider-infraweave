data "infraweave_current_stack" "example" {
}

output "current_stack_example_id" {
  value = data.infraweave_current_stack.example.id
}
