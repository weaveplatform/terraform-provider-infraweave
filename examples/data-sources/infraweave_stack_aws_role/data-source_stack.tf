data "infraweave_stack_aws_role" "stack" {
  stack_id = "payments"
}

output "stack_aws_role_stack_external_id" {
  value = data.infraweave_stack_aws_role.stack.external_id
}
