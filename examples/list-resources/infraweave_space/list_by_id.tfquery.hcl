list "infraweave_space" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "production"
  }
}
