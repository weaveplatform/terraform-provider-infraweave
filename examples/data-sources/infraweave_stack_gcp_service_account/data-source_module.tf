data "infraweave_stack_gcp_service_account" "module" {
  module_id = "terraform-aws-network"
}

output "stack_gcp_service_account_module_service_account_email" {
  value = data.infraweave_stack_gcp_service_account.module.service_account_email
}
