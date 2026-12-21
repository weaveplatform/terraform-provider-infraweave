data "infraweave_gcp_service_account" "stack" {
  stack_id = "payments"
}

output "gcp_service_account_stack_service_account_email" {
  value = data.infraweave_gcp_service_account.stack.service_account_email
}
