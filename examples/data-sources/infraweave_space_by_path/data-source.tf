data "infraweave_space_by_path" "example" {
  space_path = "Platform/Production"
}

output "space_by_path_example_name" {
  value = data.infraweave_space_by_path.example.name
}
