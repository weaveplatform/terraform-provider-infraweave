list "infraweave_module" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "network"
  }
}
