data "infraweave_policies" "example" {
  labels = ["environment:production", "team:platform"]
  type   = "PLAN"
}

output "policies_example" {
  value = { for item in data.infraweave_policies.example.policies : item.id => item.name }
}
