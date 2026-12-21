resource "infraweave_aws_integration" "example" {
  name                           = "platform-aws-integration"
  role_arn                       = "arn:aws:iam::123456789012:role/infraweave"
  autoattach_enabled             = false
  duration_seconds               = 3600
  external_id                    = "platform-production"
  generate_credentials_in_worker = true
  labels                         = ["environment:production", "team:platform"]
  region                         = "eu-west-1"
  space_id                       = "production"
  tag_assume_role                = true
}
