list "infraweave_api_key" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "deployment-bot"
  }
}
