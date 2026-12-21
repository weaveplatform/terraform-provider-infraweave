list "infraweave_policy" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "review-deletions"
  }
}
