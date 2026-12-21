data "infraweave_saved_filter" "example" {
  filter_id = "filter-production"
}

output "saved_filter_example_name" {
  value = data.infraweave_saved_filter.example.name
}
