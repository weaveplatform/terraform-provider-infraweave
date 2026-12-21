data "infraweave_bitbucket_cloud_integration" "example" {
}

output "bitbucket_cloud_integration_example_name" {
  value = data.infraweave_bitbucket_cloud_integration.example.name
}
