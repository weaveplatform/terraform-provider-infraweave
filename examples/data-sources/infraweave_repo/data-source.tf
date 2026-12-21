data "infraweave_repo" "example" {
  repo_id = "infrastructure"
}

output "repo_example_name" {
  value = data.infraweave_repo.example.name
}
