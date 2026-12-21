list "infraweave_aws_integration_attachment" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    integration_id = "production-cloud"
    id             = "aws-integration-attachment-production"
  }
}
