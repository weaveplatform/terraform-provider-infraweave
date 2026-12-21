resource "infraweave_plugin" "example" {
  name               = "platform-plugin"
  plugin_template_id = "example-plugin-template"
  stack_label        = "production"
  labels             = ["environment:production", "team:platform"]
  parameters         = { region = "eu-west-1", environment = "production" }
  space_id           = "production"
}
