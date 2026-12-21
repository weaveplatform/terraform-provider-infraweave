data "infraweave_current_space" "example" {
}

output "current_space_example_name" {
  value = data.infraweave_current_space.example.name
}
