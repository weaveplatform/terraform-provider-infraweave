list "infraweave_module" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "terraform-aws-network"
  }
}
