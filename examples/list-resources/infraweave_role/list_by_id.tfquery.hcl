list "infraweave_role" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "role-production"
  }
}
