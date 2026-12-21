resource "infraweave_stack_aws_role" "module" {
  role_arn                       = "arn:aws:iam::123456789012:role/infraweave"
  duration_seconds               = 3600
  external_id                    = "platform-production"
  generate_credentials_in_worker = true
  region                         = "eu-west-1"
  module_id                      = "terraform-aws-network"
}
