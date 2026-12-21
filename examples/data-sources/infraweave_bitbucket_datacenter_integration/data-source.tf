data "infraweave_bitbucket_datacenter_integration" "example" {
}

output "bitbucket_datacenter_integration_example_name" {
  value = data.infraweave_bitbucket_datacenter_integration.example.name
}
