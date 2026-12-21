data "infraweave_user" "example" {
  username = "operator"
}

output "user_example_id" {
  value = data.infraweave_user.example.id
}
