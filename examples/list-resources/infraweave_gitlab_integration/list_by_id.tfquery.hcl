list "infraweave_gitlab_integration" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "gitlab-integration-production"
  }
}
