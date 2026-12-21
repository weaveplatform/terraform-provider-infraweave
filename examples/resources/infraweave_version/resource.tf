resource "infraweave_version" "example" {
  module_id      = "terraform-aws-network"
  version_number = "1.0.0"
  commit_sha     = "846bfc49a8b1b8b42d7ed514c91a830e371bf103"
  keepers        = { release = "2026.12.1" }
}
