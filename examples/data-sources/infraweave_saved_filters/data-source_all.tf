data "infraweave_saved_filters" "all" {
}

output "saved_filters_all_filters" {
  value = { for item in data.infraweave_saved_filters.all.filters : item.id => item.name }
}
