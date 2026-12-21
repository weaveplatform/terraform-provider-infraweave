list "infraweave_repo_file" "by_repo_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    repo_id = "infrastructure"
  }
}
