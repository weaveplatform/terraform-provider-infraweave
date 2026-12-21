data "infraweave_aws_integration" "by_name" {
  name   = "production-cloud"
  region = "eu-west-1"
}

output "aws_integration_by_name_external_id" {
  value = data.infraweave_aws_integration.by_name.external_id
}
