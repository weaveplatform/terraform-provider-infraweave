data "infraweave_stacks" "all" {
}

output "stacks_all" {
  value = { for item in data.infraweave_stacks.all.stacks : item.stack_id => item.name }
}
