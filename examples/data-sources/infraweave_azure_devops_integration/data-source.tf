data "infraweave_azure_devops_integration" "example" {
}

output "azure_devops_integration_example_name" {
  value = data.infraweave_azure_devops_integration.example.name
}
