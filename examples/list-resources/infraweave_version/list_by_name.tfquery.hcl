list "infraweave_version" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    module_id = "terraform-aws-network"
    name      = "1.0.0"
  }
}
