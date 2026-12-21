resource "infraweave_stack_gcp_service_account" "module" {
  token_scopes = ["https://www.googleapis.com/auth/cloud-platform"]
  module_id    = "terraform-aws-network"
}
