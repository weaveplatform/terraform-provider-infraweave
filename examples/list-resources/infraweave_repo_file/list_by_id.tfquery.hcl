list "infraweave_repo_file" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    repo_id = "infrastructure"
    id      = "repo-file-production"
  }
}
