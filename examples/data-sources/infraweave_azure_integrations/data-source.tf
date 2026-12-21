data "infraweave_azure_integrations" "example" {
}

output "azure_integrations_example_integrations" {
  value = { for item in data.infraweave_azure_integrations.example.integrations : item.integration_id => item.name }
}
