variable "plugin_manifest" {
  type        = string
  description = "Contents of the plugin manifest."
}

resource "infraweave_plugin_template" "example" {
  manifest    = var.plugin_manifest
  name        = "platform-plugin-template"
  description = "Managed by the platform team"
  labels      = ["environment:production", "team:platform"]
}
