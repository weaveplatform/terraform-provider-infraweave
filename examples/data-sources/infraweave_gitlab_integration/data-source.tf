data "infraweave_gitlab_integration" "example" {
}

output "gitlab_integration_example_name" {
  value = data.infraweave_gitlab_integration.example.name
}
