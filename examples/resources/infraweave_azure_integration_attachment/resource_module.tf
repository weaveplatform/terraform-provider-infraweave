resource "infraweave_azure_integration_attachment" "module" {
  integration_id  = "production-cloud"
  read            = true
  subscription_id = "00000000-0000-0000-0000-000000000002"
  write           = true
  module_id       = "terraform-aws-network"
}
