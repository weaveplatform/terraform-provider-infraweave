data "infraweave_stack_outputs" "example" {
  stack_id = "payments"
}

output "non_sensitive_output_names" {
  value = [for item in data.infraweave_stack_outputs.example.outputs : item.id if !item.sensitive]
}
