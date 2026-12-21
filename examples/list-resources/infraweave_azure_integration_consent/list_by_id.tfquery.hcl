list "infraweave_azure_integration_consent" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "azure-integration-consent-production"
  }
}
