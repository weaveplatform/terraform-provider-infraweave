list "infraweave_aws_integration" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-aws-integration"
  }
}
