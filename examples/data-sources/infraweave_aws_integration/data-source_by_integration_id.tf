data "infraweave_aws_integration" "by_integration_id" {
  integration_id = "production-cloud"
}

output "aws_integration_by_integration_id_external_id" {
  value = data.infraweave_aws_integration.by_integration_id.external_id
}
