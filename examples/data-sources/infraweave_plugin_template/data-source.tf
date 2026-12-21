data "infraweave_plugin_template" "example" {
  plugin_template_id = "plugin-template-production"
}

output "plugin_template_example_name" {
  value = data.infraweave_plugin_template.example.name
}
