data "infraweave_azure_integration" "by_name" {
  name = "production-cloud"
}

output "azure_integration_by_name_id" {
  value = data.infraweave_azure_integration.by_name.id
}
