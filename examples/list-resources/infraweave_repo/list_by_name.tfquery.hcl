list "infraweave_repo" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "infrastructure"
  }
}
