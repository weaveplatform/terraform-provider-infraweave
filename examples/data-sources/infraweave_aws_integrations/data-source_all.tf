data "infraweave_aws_integrations" "all" {
}

output "aws_integrations_all_integrations" {
  value = { for item in data.infraweave_aws_integrations.all.integrations : item.integration_id => item.name }
}
