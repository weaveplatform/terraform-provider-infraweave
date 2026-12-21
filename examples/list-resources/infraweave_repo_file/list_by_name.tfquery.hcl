list "infraweave_repo_file" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    repo_id = "infrastructure"
    name    = "config.json"
  }
}
