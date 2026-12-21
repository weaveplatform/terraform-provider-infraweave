list "infraweave_aws_integration_attachment" "by_integration_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    integration_id = "production-cloud"
  }
}
