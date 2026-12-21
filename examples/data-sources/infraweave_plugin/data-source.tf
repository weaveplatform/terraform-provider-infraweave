data "infraweave_plugin" "example" {
  plugin_id = "plugin-production"
}

output "plugin_example_name" {
  value = data.infraweave_plugin.example.name
}
