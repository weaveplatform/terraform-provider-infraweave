data "infraweave_github_enterprise_integration" "example" {
}

output "github_enterprise_integration_example_name" {
  value = data.infraweave_github_enterprise_integration.example.name
}
