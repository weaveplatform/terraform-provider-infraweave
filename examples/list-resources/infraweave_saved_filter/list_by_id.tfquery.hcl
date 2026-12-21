list "infraweave_saved_filter" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "saved-filter-production"
  }
}
