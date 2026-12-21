list "infraweave_mounted_file" "by_module_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    module_id = "terraform-aws-network"
  }
}
