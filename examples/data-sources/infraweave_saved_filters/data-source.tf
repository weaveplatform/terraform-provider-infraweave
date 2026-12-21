data "infraweave_saved_filters" "example" {
  filter_name = "platform-stacks"
  filter_type = "stacks"
}

output "saved_filters_example_filters" {
  value = { for item in data.infraweave_saved_filters.example.filters : item.id => item.name }
}
