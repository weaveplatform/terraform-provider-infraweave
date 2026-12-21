list "infraweave_aws_role" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "aws-role-production"
  }
}
