# Run inside a stack where the provider can resolve the current stack ID.
data "infraweave_current_stack" "active" {}

data "infraweave_stack_outputs" "active" {
  stack_id = data.infraweave_current_stack.active.id
}

output "output_descriptions" {
  value = { for item in data.infraweave_stack_outputs.active.outputs : item.id => item.description if !item.sensitive }
}
