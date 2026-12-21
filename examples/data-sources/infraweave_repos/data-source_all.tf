data "infraweave_repos" "all" {
  space_id = "production"
}

output "repos_all" {
  value = { for item in data.infraweave_repos.all.repos : item.repo_id => item.name }
}
