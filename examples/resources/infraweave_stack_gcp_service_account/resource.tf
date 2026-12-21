resource "infraweave_stack_gcp_service_account" "example" {
  token_scopes = ["https://www.googleapis.com/auth/cloud-platform"]
  stack_id     = "payments"
}
