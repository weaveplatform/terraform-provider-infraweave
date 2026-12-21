list "infraweave_default_runner_image" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "default-runner-image-production"
  }
}
