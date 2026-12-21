list "infraweave_azure_devops_integration" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "azure-devops-integration-production"
  }
}
