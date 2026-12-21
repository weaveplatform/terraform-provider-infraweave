data "infraweave_spaces" "all" {
}

output "spaces_all" {
  value = { for item in data.infraweave_spaces.all.spaces : item.space_id => item.name }
}
