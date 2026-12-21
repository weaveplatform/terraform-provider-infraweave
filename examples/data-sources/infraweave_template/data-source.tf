data "infraweave_template" "example" {
  template_id = "network"
}

output "template_example_name" {
  value = data.infraweave_template.example.name
}
