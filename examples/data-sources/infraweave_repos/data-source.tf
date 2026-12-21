data "infraweave_repos" "example" {
  labels   = ["environment:production", "team:platform"]
  space_id = "production"
}

output "repos_example" {
  value = { for item in data.infraweave_repos.example.repos : item.repo_id => item.name }
}
