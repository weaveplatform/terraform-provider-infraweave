list "infraweave_version" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    module_id = "terraform-aws-network"
    id        = "version-production"
  }
}
