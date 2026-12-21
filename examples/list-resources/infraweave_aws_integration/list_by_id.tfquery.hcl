list "infraweave_aws_integration" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "aws-integration-production"
  }
}
