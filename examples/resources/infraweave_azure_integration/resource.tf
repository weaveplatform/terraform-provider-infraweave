resource "infraweave_azure_integration" "example" {
  name                    = "platform-azure-integration"
  tenant_id               = "00000000-0000-0000-0000-000000000001"
  autoattach_enabled      = false
  default_subscription_id = "00000000-0000-0000-0000-000000000002"
  labels                  = ["environment:production", "team:platform"]
  space_id                = "production"
}
