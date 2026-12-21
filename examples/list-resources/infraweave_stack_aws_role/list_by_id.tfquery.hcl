list "infraweave_stack_aws_role" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "stack-aws-role-production"
  }
}
