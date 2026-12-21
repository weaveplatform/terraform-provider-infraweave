data "infraweave_stack_gcp_service_account" "stack" {
  stack_id = "payments"
}

output "stack_gcp_service_account_stack_service_account_email" {
  value = data.infraweave_stack_gcp_service_account.stack.service_account_email
}
