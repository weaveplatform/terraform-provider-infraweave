data "infraweave_space" "example" {
  space_id = "production"
}

output "space_example_name" {
  value = data.infraweave_space.example.name
}
