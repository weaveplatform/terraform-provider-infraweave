list "infraweave_gitlab_integration" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-gitlab-integration"
  }
}
