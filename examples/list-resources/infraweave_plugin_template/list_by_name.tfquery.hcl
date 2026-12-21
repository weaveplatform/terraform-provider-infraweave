list "infraweave_plugin_template" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-plugin-template"
  }
}
