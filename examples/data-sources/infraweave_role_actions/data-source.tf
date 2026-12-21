data "infraweave_role_actions" "example" {
}

output "role_actions_example_actions" {
  value = data.infraweave_role_actions.example.actions
}
