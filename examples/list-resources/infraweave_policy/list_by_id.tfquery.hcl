list "infraweave_policy" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "policy-production"
  }
}
