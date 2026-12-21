list "infraweave_azure_integration_attachment" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    integration_id = "production-cloud"
    id             = "azure-integration-attachment-production"
  }
}
