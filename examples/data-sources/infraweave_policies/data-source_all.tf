data "infraweave_policies" "all" {
}

output "policies_all" {
  value = { for item in data.infraweave_policies.all.policies : item.id => item.name }
}
