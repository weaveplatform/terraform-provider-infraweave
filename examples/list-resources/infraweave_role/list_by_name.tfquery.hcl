list "infraweave_role" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "production-reader"
  }
}
