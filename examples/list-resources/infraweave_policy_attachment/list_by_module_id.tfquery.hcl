list "infraweave_policy_attachment" "by_module_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    module_id = "terraform-aws-network"
  }
}
