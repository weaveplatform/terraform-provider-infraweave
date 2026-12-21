list "infraweave_azure_devops_integration" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-azure-devops-integration"
  }
}
