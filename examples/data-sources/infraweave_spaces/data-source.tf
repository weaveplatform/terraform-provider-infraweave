data "infraweave_spaces" "example" {
  labels = ["environment:production", "team:platform"]
}

output "spaces_example" {
  value = { for item in data.infraweave_spaces.example.spaces : item.space_id => item.name }
}
