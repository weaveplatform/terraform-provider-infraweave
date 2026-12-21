list "infraweave_plugin_template" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "plugin-template-production"
  }
}
