data "infraweave_module" "example" {
  module_id = "terraform-aws-network"
}

output "module_example_name" {
  value = data.infraweave_module.example.name
}
