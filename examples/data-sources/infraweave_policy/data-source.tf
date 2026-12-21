data "infraweave_policy" "example" {
  policy_id = "review-deletions"
}

output "policy_example_name" {
  value = data.infraweave_policy.example.name
}
