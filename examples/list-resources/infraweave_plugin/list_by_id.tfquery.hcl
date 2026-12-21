list "infraweave_plugin" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "plugin-production"
  }
}
