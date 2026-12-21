data "infraweave_azure_integration" "by_integration_id" {
  integration_id = "production-cloud"
}

output "azure_integration_by_integration_id_name" {
  value = data.infraweave_azure_integration.by_integration_id.name
}
