resource "infraweave_azure_integration_attachment" "example" {
  integration_id  = "production-cloud"
  read            = true
  subscription_id = "00000000-0000-0000-0000-000000000002"
  write           = true
  stack_id        = "payments"
}
