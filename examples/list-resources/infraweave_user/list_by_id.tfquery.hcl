list "infraweave_user" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "user-production"
  }
}
