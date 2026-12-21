list "infraweave_saved_filter" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-saved-filter"
  }
}
