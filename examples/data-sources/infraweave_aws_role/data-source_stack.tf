data "infraweave_aws_role" "stack" {
  stack_id = "payments"
}

output "aws_role_stack_external_id" {
  value = data.infraweave_aws_role.stack.external_id
}
