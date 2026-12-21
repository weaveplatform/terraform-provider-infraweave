resource "infraweave_aws_integration_attachment" "module" {
  integration_id = "production-cloud"
  read           = true
  write          = true
  module_id      = "terraform-aws-network"
}
