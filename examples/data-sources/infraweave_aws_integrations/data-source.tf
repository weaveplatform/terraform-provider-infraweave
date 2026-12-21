data "infraweave_aws_integrations" "example" {
  labels = ["environment:production", "team:platform"]
}

output "aws_integrations_example_integrations" {
  value = { for item in data.infraweave_aws_integrations.example.integrations : item.integration_id => item.name }
}
