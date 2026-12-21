resource "infraweave_aws_integration_attachment" "example" {
  integration_id = "production-cloud"
  read           = true
  write          = true
  stack_id       = "payments"
}
